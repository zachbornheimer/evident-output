package evo

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/zachbornheimer/evident-output/v2/internal/change"
)

type humanExpect struct {
	contains    []string
	excludes    []string
	exactCounts map[string]int
	minCounts   map[string]int
}

type coalesceCase struct {
	name    string
	runName string
	plain   bool
	dryRun  bool
	discard bool
	program func(*Run)
	human   humanExpect
	model   func(*testing.T, *Run)
}

func TestConclusionCoalescing(t *testing.T) {
	for _, c := range conclusionCoalesceCases() {
		t.Run(c.name, func(t *testing.T) {
			assertCoalesceCase(t, c)
		})
	}
}

func conclusionCoalesceCases() []coalesceCase {
	return []coalesceCase{
		{
			name:    "single matching change suppresses trailing conclusion",
			runName: "librarian",
			plain:   true,
			program: func(out *Run) {
				out.Task("librarian").Define(engineEffectOf(change.EffectAdd, "file", 1))
			},
			human: humanExpect{
				contains:    []string{"added"},
				exactCounts: map[string]int{"[changed]": 1},
			},
			model: requireHeadlineChanged,
		},
		{
			name:    "single matching plan suppresses trailing conclusion",
			runName: "librarian",
			plain:   true,
			dryRun:  true,
			program: func(out *Run) {
				out.Task("librarian").Define(effectOf(Update, "file", 1))
			},
			human: humanExpect{exactCounts: map[string]int{"[planned]": 1}},
		},
		{
			name:    "change plus failure keeps conclusion",
			runName: "librarian",
			plain:   true,
			program: func(out *Run) {
				out.Task("librarian").Define(engineEffectOf(change.EffectAdd, "file", 7))
				out.Task("placement").fail("not writable", On("arr/x"))
			},
			human: humanExpect{contains: []string{"[failed]", "[changed]"}},
		},
		{
			name:    "multiple changes keep conclusion",
			runName: "tool",
			plain:   true,
			program: func(out *Run) {
				out.Task("files").Define(engineEffectOf(change.EffectAdd, "file", 1))
				out.Task("manifest").Define(effectOf(Update, "entry", 1))
			},
			human: humanExpect{minCounts: map[string]int{"[changed]": 3}},
		},
		{
			name:    "subject mismatch keeps conclusion",
			runName: "tool",
			plain:   true,
			program: func(out *Run) {
				out.Task("other-subject").Define(engineEffectOf(change.EffectAdd, "x", 1))
			},
			human: humanExpect{minCounts: map[string]int{"[changed]": 2}},
		},
		{
			name:    "next command keeps conclusion",
			runName: "tool",
			plain:   true,
			program: func(out *Run) {
				effect := engineEffectOf(change.EffectAdd, "x", 1)
				recordProblemBeforeEffect(out.Task("tool"), func(task *Task) {
					task.Problem("working tree state not checked", nextCommand("git", "status"))
				}, effect)
			},
			human: humanExpect{contains: []string{"git"}},
		},
		{
			name:    "json keeps conclusion",
			runName: "tool",
			discard: true,
			program: func(out *Run) {
				out.Task("tool").Define(engineEffectOf(change.EffectAdd, "x", 1))
			},
			model: requireSnapshotChanged,
		},
		{
			name:    "title without semantic report omits human conclusion",
			runName: "zq",
			plain:   true,
			program: func(out *Run) {
				out.println("zq v0.2.14")
			},
			human: humanExpect{excludes: []string{"[succeeded]", "[unchanged]"}},
			model: requireHeadlineSucceeded,
		},
		{
			name:    "single matching item omits repeated conclusion",
			runName: "database",
			plain:   true,
			program: func(out *Run) {
				succeed(out.Task("database"))
			},
			human: humanExpect{
				excludes:    []string{"[succeeded]"},
				exactCounts: map[string]int{"database": 1},
			},
		},
		{
			name:    "single item for broader subject keeps conclusion",
			runName: "release v1.4",
			plain:   true,
			program: func(out *Run) {
				out.Task("release signature").block("signature is missing")
			},
			human: humanExpect{contains: []string{"[refused]  release v1.4"}},
		},
		{
			name:    "multiple items keep aggregate conclusion",
			runName: "repository",
			plain:   true,
			program: func(out *Run) {
				succeed(out.Task("working tree"))
				succeed(out.Task("branches"))
			},
			human: humanExpect{contains: []string{"[succeeded]  repository"}},
		},
	}
}

func assertCoalesceCase(t *testing.T, c coalesceCase) {
	t.Helper()
	var buf bytes.Buffer
	stderr := io.Writer(&buf)
	if c.discard {
		stderr = io.Discard
	}
	cfg := Config{Name: c.runName, DryRun: c.dryRun, Facades: Facades{Stderr: stderr}}
	var out *Run
	if c.plain {
		cfg.Output = Plain
		out = openRun(cfg, tuning{color: colorNever})
	} else {
		out = openRun(cfg, tuning{})
	}
	t.Cleanup(func() { _ = out.close() })
	c.program(out)
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
	assertHuman(t, buf.String(), c.human)
	if c.model != nil {
		c.model(t, out)
	}
}

func assertHuman(t *testing.T, got string, want humanExpect) {
	t.Helper()
	for _, s := range want.contains {
		if !strings.Contains(got, s) {
			t.Fatalf("missing %q:\n%s", s, got)
		}
	}
	for _, s := range want.excludes {
		if strings.Contains(got, s) {
			t.Fatalf("unexpected %q:\n%s", s, got)
		}
	}
	for needle, n := range want.exactCounts {
		if gotN := strings.Count(got, needle); gotN != n {
			t.Fatalf("%q count = %d, want %d:\n%s", needle, gotN, n, got)
		}
	}
	for needle, n := range want.minCounts {
		if gotN := strings.Count(got, needle); gotN < n {
			t.Fatalf("%q count = %d, want at least %d:\n%s", needle, gotN, n, got)
		}
	}
}

func requireHeadlineChanged(t *testing.T, out *Run) {
	t.Helper()
	if out.conclusion().headline() != headlineChanged {
		t.Fatalf("conclusion state = %v", out.conclusion().headline())
	}
}

func requireHeadlineSucceeded(t *testing.T, out *Run) {
	t.Helper()
	if out.conclusion().headline() != headlineSucceeded {
		t.Fatalf("title-only conclusion = %v, want %v", out.conclusion().headline(), headlineSucceeded)
	}
}

func requireSnapshotChanged(t *testing.T, out *Run) {
	t.Helper()
	requireHeadlineChanged(t, out)
	snap := out.snapshot()
	if snap.Conclusion == nil || len(snap.Changes) != 1 {
		t.Fatalf("snapshot must keep Conclusion and Changes: %#v", snap)
	}
}

func recordProblemBeforeEffect(task *Task, note func(*Task), effect func(context.Context) error) {
	ready := make(chan struct{})
	task.Define(func(ctx context.Context) error {
		<-ready
		return effect(ctx)
	})
	note(task)
	close(ready)
}
