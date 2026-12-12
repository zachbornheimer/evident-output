package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// cliBin is the CLI built once in TestMain; every test runs that binary.
var cliBin string

// allCommands are the names help must state, in the CLI's own help order.
var allCommands = []string{"adopt", "review", "preview", "explain", "contract", "version"}

// TestMain builds the CLI once so the tests exercise the real process without
// rebuilding it per test.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "evident-output-cli")
	if err != nil {
		fmt.Fprintln(os.Stderr, "evident-output tests: temp dir:", err)
		os.Exit(1)
	}
	cliBin = filepath.Join(dir, "evident-output")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", cliBin, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "evident-output tests: build: %v\n%s", err, out)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// runCLI runs the built CLI and reports its stdout, its stderr and its exit
// status, each stream kept separate.
func runCLI(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(cliBin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("%v: %v", args, err)
	}
	return stdout.String(), stderr.String(), exit.ExitCode()
}

// decodeJSON decodes a JSON page a command wrote to stdout.
func decodeJSON(t *testing.T, out string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(out), v); err != nil {
		t.Fatalf("decode json: %v\n%s", err, out)
	}
}

// writeFile writes one fixture file, creating its directory, and fails the test
// when it cannot.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

const badGoSource = `package p
import (
  "fmt"
  evo "github.com/zachbornheimer/evident-output/v2"
)
func f() {
  out := evo.Init(evo.Config{})
  t := out.Task("x")
  t.Start()
  fmt.Printf("hi")
}
`

func warnGoSource(name string) string {
	return "package p\n\nimport evo \"github.com/zachbornheimer/evident-output/v2\"\n\nfunc f(task *evo.TaskHandle) { task.Warn(\"" + name + "\") }\n"
}

func TestCLI_ReviewFileReportsFindingsOnStdout(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "bad.go")
	writeFile(t, src, badGoSource)
	stdout, stderr, code := runCLI(t, "review", src)
	if code != 1 {
		t.Fatalf("review exit = %d, want 1\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "STREAM-003") {
		t.Fatalf("review stdout missing STREAM-003:\n%s", stdout)
	}
	var res struct {
		Findings []json.RawMessage `json:"findings"`
	}
	decodeJSON(t, stdout, &res)
	if len(res.Findings) == 0 {
		t.Fatalf("review json has no findings:\n%s", stdout)
	}
	if stderr != "" {
		t.Fatalf("review must write findings to stdout only, stderr: %s", stderr)
	}
}

func TestCLI_ReviewDirectoryMergesFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.go"), warnGoSource("a"))
	writeFile(t, filepath.Join(dir, "b.go"), warnGoSource("b"))
	stdout, _, code := runCLI(t, "review", dir)
	if code != 1 {
		t.Fatalf("review exit = %d, want 1\n%s", code, stdout)
	}
	if !strings.Contains(stdout, "API-032") {
		t.Fatalf("review stdout missing API-032:\n%s", stdout)
	}
	if !strings.Contains(stdout, "a.go") || !strings.Contains(stdout, "b.go") {
		t.Fatalf("review must merge both files:\n%s", stdout)
	}
}

func TestCLI_AdoptPrintsPagedJSON(t *testing.T) {
	mixed := filepath.Join("..", "..", "internal", "agent", "adopt", "testdata", "mixed")
	stdout, stderr, code := runCLI(t, "adopt", mixed)
	if code != 0 {
		t.Fatalf("adopt exit = %d, want 0\nstderr: %s", code, stderr)
	}
	var page map[string]any
	decodeJSON(t, stdout, &page)
	for _, key := range []string{"findings", "rung", "remaining", "next_cursor", "next_action"} {
		if _, ok := page[key]; !ok {
			t.Errorf("adopt json missing %s:\n%s", key, stdout)
		}
	}
	if page["next_action"] == "clean" {
		t.Fatalf("mixed fixture is not clean:\n%s", stdout)
	}
	raw, _ := json.Marshal(page["findings"])
	if !strings.Contains(string(raw), "log.Fatal") && !strings.Contains(string(raw), "fmt.Printf") {
		t.Fatalf("adopt findings missing mixed patterns:\n%s", stdout)
	}
}

func TestCLI_HelpNamesEveryCommand(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout, _, code := runCLI(t, args...)
			if code != 0 {
				t.Fatalf("%v exit = %d, want 0", args, code)
			}
			for _, command := range allCommands {
				if !strings.Contains(stdout, command) {
					t.Fatalf("%v help does not name %s:\n%s", args, command, stdout)
				}
			}
		})
	}
}

func TestCLI_CommandHelpStatesItsUse(t *testing.T) {
	for _, command := range []string{"review", "contract", "preview"} {
		t.Run(command, func(t *testing.T) {
			stdout, _, code := runCLI(t, command, "--help")
			if code != 0 {
				t.Fatalf("%s --help exit = %d, want 0", command, code)
			}
			if want := "evident-output " + command; !strings.Contains(stdout, want) {
				t.Fatalf("%s --help does not state its use:\n%s", command, stdout)
			}
		})
	}
}

func TestCLI_PreviewRendersEveryEndingAsSuccess(t *testing.T) {
	for _, state := range []string{"ok", "blocked", "failed"} {
		t.Run(state, func(t *testing.T) {
			stdout, _, code := runCLI(t, "preview", "--state="+state, "--subject=demo")
			if code != 0 {
				t.Fatalf("preview --state=%s exit = %d, want 0", state, code)
			}
			var page struct {
				Profiles []json.RawMessage `json:"profiles"`
			}
			decodeJSON(t, stdout, &page)
			if len(page.Profiles) == 0 {
				t.Fatalf("preview --state=%s json has no profiles:\n%s", state, stdout)
			}
		})
	}
}

func TestCLI_ExplainRulePrintsRule(t *testing.T) {
	stdout, _, code := runCLI(t, "explain", "STREAM-003")
	if code != 0 {
		t.Fatalf("explain exit = %d, want 0", code)
	}
	var rule struct {
		ID string `json:"id"`
	}
	decodeJSON(t, stdout, &rule)
	if rule.ID != "STREAM-003" {
		t.Fatalf("explain json id = %q, want STREAM-003:\n%s", rule.ID, stdout)
	}
}

func TestCLI_ContractMatchesModuleRoot(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runCLI(t, "contract", "--dir", root)
	if code != 0 {
		t.Fatalf("contract exit = %d, want 0\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("contract of the module root must be silent:\nstdout: %s\nstderr: %s", stdout, stderr)
	}
}

func TestCLI_ContractReportsLabeledMismatchesOnStderr(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "p.go"), "package p\n\ntype OnlyType struct{}\n")
	writeFile(t, filepath.Join(dir, "testdata", "api_golden.txt"), "type Other\n")
	writeFile(t, filepath.Join(dir, "testdata", "api_required.txt"), "File\n")
	stdout, stderr, code := runCLI(t, "contract", "--dir", dir)
	if code != 1 {
		t.Fatalf("contract exit = %d, want 1\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	for _, want := range []string{"extra:", "missing:", "required-missing:", "File"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("contract stderr missing %q:\n%s", want, stderr)
		}
	}
}
