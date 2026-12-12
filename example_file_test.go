package evo

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/zachbornheimer/evident-output/v2/testkit"
)

// ExampleFileSpec declares one managed-state file resource — constructing
// it performs no I/O; passing it to File is what creates, rewrites on
// drift, or no-ops when Path/Contents/Mode already match.
func ExampleFileSpec() {
	dir, err := os.MkdirTemp("", "evo-example-filespec")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()

	spec := FileSpec{
		Path:     filepath.Join(dir, "config.json"),
		Contents: []byte(`{"ok":true}`),
		Mode:     0o644,
	}
	fmt.Println(spec.Path != "")
	// Output:
	// true
}

// ExampleFileFS is the facade every File call performs filesystem I/O
// through instead of the os package directly — testkit.FileFS satisfies it
// deterministically for tests (including scripting a chmod failure);
// production uses the real filesystem.
func ExampleFileFS() {
	dir, err := os.MkdirTemp("", "evo-example-filefs")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "config.json")

	fsys := testkit.NewFileFS()
	// State.Dir isolates this example's manifest to its own temp
	// directory (spec §11.3) — without it, File's default manifest
	// path is derived from the real machine cache dir and can
	// contend with any other concurrently running File caller.
	out := openRun(Config{
		Output:  Plain,
		State:   State{Dir: dir},
		Facades: Facades{FS: fsys, Stdout: io.Discard, Stderr: io.Discard},
	}, tuning{})
	agent := out.Task("write config")
	agent.Define(func(ctx context.Context) error {
		return File(ctx, FileSpec{Path: path, Contents: []byte(`{"ok":true}`)})
	})
	_ = out.finish()

	contents, err := os.ReadFile(path)
	fmt.Println(err == nil, string(contents))
	// Output:
	// true {"ok":true}
}
