package evo_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	evo "github.com/zachbornheimer/evident-output/v2"
	"github.com/zachbornheimer/evident-output/v2/testkit"
)

// Constructing an ExecSpec performs no I/O. Exec reconciles the command
// against its inputs and recorded outputs inside a Task's Define callback.
func ExampleExecSpec() {
	spec := evo.ExecSpec{
		Argv:    []string{"python3", "generate.py", "input.xlsx", "out.bin"},
		Inputs:  []string{"generate.py", "input.xlsx"},
		Outputs: []string{"out.bin"},
	}
	_, _ = os.Stdout.WriteString(spec.Argv[0] + " " + strconv.Itoa(len(spec.Argv)-1) + "\n")
	// Output:
	// python3 3
}

// Exec owns spawning, capture and output verification. A scripted process
// replaces the child in this example; a real generator creates the output itself.
func ExampleExec() {
	dir, cleanup := scratchDir()
	defer cleanup()
	outPath := filepath.Join(dir, "out.bin")
	if err := os.WriteFile(outPath, []byte("generated"), 0o644); err != nil {
		panic(err)
	}

	runner := testkit.NewProcessRunner()
	runner.Script("/usr/bin/tool", testkit.ScriptedProcess{ExitCode: 0})
	var buf bytes.Buffer
	cfg := evo.Config{Name: "tool", Output: evo.Plain, State: evo.State{Dir: dir},
		Facades: evo.Facades{Stdout: io.Discard, Stderr: &buf, Process: runner}}
	evo.Execute(context.Background(), cfg, func(_ context.Context, r *evo.Run) error {
		r.Task("generate").Define(func(ctx context.Context) error {
			_, err := evo.Exec(ctx, evo.ExecSpec{
				Argv:    []string{"/usr/bin/tool", "--out", outPath},
				Outputs: []string{outPath},
			})
			return err
		})
		return nil
	})
	_, _ = os.Stdout.Write(buf.Bytes())
	// Output:
	// ✓ generate
	// [changed] generate  ran /usr/bin/tool
	//
	// [changed]  tool
}

// A nonzero child exit returns both ErrExecNonzeroExit and the captured
// diagnostic tail. Complete machine data belongs in a declared output file.
func ExampleExecResult() {
	runner := testkit.NewProcessRunner()
	runner.Script("/usr/bin/lint", testkit.ScriptedProcess{
		ExitCode: 1,
		Stdout:   []string{"file.go:10: unused variable", "file.go:22: missing return"},
	})
	dir, cleanup := scratchDir()
	defer cleanup()

	var buf bytes.Buffer
	cfg := evo.Config{Name: "tool", Output: evo.Plain, State: evo.State{Dir: dir},
		Facades: evo.Facades{Stdout: io.Discard, Stderr: &buf, Process: runner}}
	evo.Execute(context.Background(), cfg, func(_ context.Context, r *evo.Run) error {
		r.Task("lint").Define(func(ctx context.Context) error {
			result, err := evo.Exec(ctx, evo.ExecSpec{Argv: []string{"/usr/bin/lint"}})
			if !errors.Is(err, evo.ErrExecNonzeroExit) {
				return err
			}
			findings := strings.Split(strings.TrimSpace(result.Stdout), "\n")
			return fmt.Errorf("%d lint finding(s) (exit %d)", len(findings), result.ExitCode)
		})
		return nil
	})
	_, _ = os.Stdout.Write(buf.Bytes())
	// Output:
	// ✗ lint  2 lint finding(s) (exit 1)
	//    └─ Last 2 lines:
	//       file.go:10: unused variable
	//       file.go:22: missing return
	//
	// [failed]  tool
}

// A scripted Process can be exercised directly without starting a child.
func ExampleProcess_runner() {
	runner := testkit.NewProcessRunner()
	runner.Script("/usr/bin/tool", testkit.ScriptedProcess{ExitCode: 0})
	exitCode, err := runner.Run(context.Background(), []string{"/usr/bin/tool"}, "", nil, io.Discard, io.Discard)
	_, _ = os.Stdout.WriteString(strconv.FormatBool(err == nil) + " " + strconv.Itoa(exitCode) + "\n")
	// Output:
	// true 0
}

// Config.Facades installs the process implementation used by Exec.
func ExampleConfig_runner() {
	runner := testkit.NewProcessRunner()
	runner.Script("/usr/bin/tool", testkit.ScriptedProcess{ExitCode: 0})

	var buf bytes.Buffer
	cfg := evo.Config{Name: "tool", Output: evo.Plain,
		Facades: evo.Facades{Stdout: io.Discard, Stderr: &buf, Process: runner}}
	evo.Execute(context.Background(), cfg, func(_ context.Context, r *evo.Run) error {
		r.Task("demo").Define(func(context.Context) error { return nil })
		return nil
	})
	_, _ = os.Stdout.Write(buf.Bytes())
	// Output:
	// ✓ demo
	//
	// [succeeded]  tool
}
