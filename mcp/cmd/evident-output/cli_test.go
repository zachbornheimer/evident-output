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

// The CLI's exit statuses, named once for every test that asserts one.
const (
	exitClean    = 0
	exitFindings = 1
)

// evoModule is the module whose dialect the review fixtures are written in.
const evoModule = "github.com/zachbornheimer/evident-output/v2"

// adoptFixture is the repository-relative pre-adoption tree the adopt page is
// asserted against.
const adoptFixture = "mcp/internal/agent/adopt/testdata/mixed"

type reviewPage struct {
	Findings []json.RawMessage `json:"findings"`
}

type previewPage struct {
	Profiles []json.RawMessage `json:"profiles"`
}

type explainPage struct {
	ID string `json:"id"`
}

// cliBin is the CLI built once in TestMain; every test runs that binary.
var cliBin string

// TestMain builds the CLI once so the tests exercise the real process without
// rebuilding it per test.
func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	dir, err := os.MkdirTemp("", "evident-output-cli")
	if err != nil {
		fmt.Fprintln(os.Stderr, "evident-output tests: temp dir:", err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	cliBin = filepath.Join(dir, "evident-output")
	if out, err := buildCLI(); err != nil {
		fmt.Fprintf(os.Stderr, "evident-output tests: build: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

func buildCLI() ([]byte, error) {
	build := exec.Command("go", "build", "-buildvcs=false", "-o", cliBin, ".")
	build.Dir = "."
	return build.CombinedOutput()
}

// cliResult is one run of the CLI: both streams kept separate, and its exit
// status.
type cliResult struct {
	stdout string
	stderr string
	exit   int
}

func runCLI(t *testing.T, args ...string) cliResult {
	t.Helper()
	cmd := exec.Command(cliBin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := cliResult{stdout: stdout.String(), stderr: stderr.String()}
	if err == nil {
		return result
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("run %v: %v", args, err)
	}
	result.exit = exit.ExitCode()
	return result
}

func requireExit(t *testing.T, got cliResult, want int) {
	t.Helper()
	if got.exit != want {
		t.Fatalf("exit = %d, want %d\nstdout: %s\nstderr: %s", got.exit, want, got.stdout, got.stderr)
	}
}

func requireStdout(t *testing.T, got cliResult, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got.stdout, w) {
			t.Errorf("stdout does not name %s:\n%s", w, got.stdout)
		}
	}
}

func decodeJSON[T any](t *testing.T, got cliResult) T {
	t.Helper()
	var page T
	if err := json.Unmarshal([]byte(got.stdout), &page); err != nil {
		t.Fatalf("decode stdout: %v\nstdout: %s\nstderr: %s", err, got.stdout, got.stderr)
	}
	return page
}

func jsonString(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode json string %s: %v", raw, err)
	}
	return value
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// moduleRoot is the repository root; this package sits three levels below it.
func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("locate module root: %v", err)
	}
	return root
}

func fixturePath(t *testing.T, slashPath string) string {
	t.Helper()
	return filepath.Join(moduleRoot(t), filepath.FromSlash(slashPath))
}

func badGoSource() string {
	return fmt.Sprintf(`package p
import (
  "fmt"
  evo %q
)
func f() {
  out := evo.Init(evo.Config{})
  t := out.Task("x")
  t.Start()
  fmt.Printf("hi")
}
`, evoModule)
}

func warnGoSource(name string) string {
	return fmt.Sprintf(`package p

import evo %q

func f(task *evo.TaskHandle) { task.Warn(%q) }
`, evoModule, name)
}

func TestCLI_ReviewFileReportsFindingsOnStdout(t *testing.T) {
	src := filepath.Join(t.TempDir(), "bad.go")
	writeFixture(t, src, badGoSource())

	got := runCLI(t, "review", src)
	requireExit(t, got, exitFindings)

	if page := decodeJSON[reviewPage](t, got); len(page.Findings) == 0 {
		t.Fatalf("review page has no findings:\n%s", got.stdout)
	}
	requireStdout(t, got, "STREAM-003")
	if got.stderr != "" {
		t.Fatalf("review wrote findings to stderr:\n%s", got.stderr)
	}
}

func TestCLI_ReviewDirectoryMergesFiles(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, filepath.Join(dir, "a.go"), warnGoSource("a"))
	writeFixture(t, filepath.Join(dir, "b.go"), warnGoSource("b"))

	got := runCLI(t, "review", dir)
	requireExit(t, got, exitFindings)
	requireStdout(t, got, "API-032", "a.go", "b.go")
}

func TestCLI_AdoptReportsMixedFindingsAsAPage(t *testing.T) {
	got := runCLI(t, "adopt", fixturePath(t, adoptFixture))
	requireExit(t, got, exitClean)

	page := decodeJSON[map[string]json.RawMessage](t, got)
	for _, key := range []string{"findings", "rung", "remaining", "next_cursor", "next_action"} {
		if _, ok := page[key]; !ok {
			t.Errorf("adopt page is missing %s:\n%s", key, got.stdout)
		}
	}
	if next := jsonString(t, page["next_action"]); next == "clean" {
		t.Fatalf("adopt of the mixed fixture reports next_action = %q:\n%s", next, got.stdout)
	}
	// Page one carries the Main rung's pattern; the fixture's other patterns
	// come on the later pages that remaining and next_cursor announce.
	if !strings.Contains(string(page["findings"]), "log.Fatal") {
		t.Errorf("adopt findings do not name log.Fatal:\n%s", page["findings"])
	}
}

func TestCLI_HelpNamesEveryCommand(t *testing.T) {
	helpCommands := []string{"adopt", "review", "preview", "explain", "contract", "version"}
	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			got := runCLI(t, args...)
			requireExit(t, got, exitClean)
			requireStdout(t, got, helpCommands...)
		})
	}
}

func TestCLI_CommandHelpStatesItsUse(t *testing.T) {
	for _, command := range []string{"review", "contract", "preview"} {
		t.Run(command, func(t *testing.T) {
			got := runCLI(t, command, "--help")
			requireExit(t, got, exitClean)
			requireStdout(t, got, "evident-output "+command)
		})
	}
}

func TestCLI_PreviewRendersEveryEndingAsSuccess(t *testing.T) {
	for _, state := range []string{"ok", "blocked", "failed"} {
		t.Run(state, func(t *testing.T) {
			got := runCLI(t, "preview", "--state="+state, "--subject=demo")
			requireExit(t, got, exitClean)
			if page := decodeJSON[previewPage](t, got); len(page.Profiles) == 0 {
				t.Fatalf("preview --state=%s page has no profiles:\n%s", state, got.stdout)
			}
		})
	}
}

func TestCLI_ExplainRulePrintsRule(t *testing.T) {
	got := runCLI(t, "explain", "STREAM-003")
	requireExit(t, got, exitClean)
	if page := decodeJSON[explainPage](t, got); page.ID != "STREAM-003" {
		t.Fatalf("explain page id = %q, want STREAM-003:\n%s", page.ID, got.stdout)
	}
}

func TestCLI_ContractMatchesModuleRoot(t *testing.T) {
	got := runCLI(t, "contract", "--dir", moduleRoot(t))
	requireExit(t, got, exitClean)
	if got.stdout != "" || got.stderr != "" {
		t.Fatalf("contract of the module root is not silent:\nstdout: %s\nstderr: %s", got.stdout, got.stderr)
	}
}

func TestCLI_ContractReportsLabeledMismatchesOnStderr(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, filepath.Join(dir, "p.go"), "package p\n\ntype OnlyType struct{}\n")
	writeFixture(t, filepath.Join(dir, "testdata", "api_golden.txt"), "type Other\n")
	writeFixture(t, filepath.Join(dir, "testdata", "api_required.txt"), "File\n")

	got := runCLI(t, "contract", "--dir", dir)
	requireExit(t, got, exitFindings)
	for _, want := range []string{"extra:", "missing:", "required-missing:", "File"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("contract stderr does not label %q:\n%s", want, got.stderr)
		}
	}
}
