package evo

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// TestTask_RunsOnlyWhenTheSchedulerStartsIt pins the lifecycle CONTRACT section 4
// states: a Task is Pending from its declaration until the scheduler starts
// its callback, whatever it was narrated before then. The scheduler's start
// is what moves it to Running so the row can spin, and a Sequence child that
// has not started stays Pending so later siblings do not all spin at once.
func TestTask_RunsOnlyWhenTheSchedulerStartsIt(t *testing.T) {
	out := openRun(Config{Facades: Facades{Stderr: io.Discard}}, tuning{})
	t.Cleanup(func() { _ = out.close() })

	task := out.Task("install")
	if got := task.snapshot().State; got != pending {
		t.Fatalf("standalone state at declare = %v, want Pending", got)
	}
	task.Doing("working")
	if got := task.snapshot().State; got != pending {
		t.Fatalf("state after narration = %v, want Pending", got)
	}
	task.startForTest()
	if got := task.snapshot().State; got != running {
		t.Fatalf("state after the scheduler started it = %v, want Running", got)
	}

	seq := out.Sequence("steps")
	later := seq.Task("two")
	if got := later.snapshot().State; got != pending {
		t.Fatalf("sequence child state at declare = %v, want Pending", got)
	}
}

// TestTask_NarrationBeforeStartIsHeldNotStarting pins the other side: Phase,
// Progress and Bytes before the scheduler starts a Task leave it Pending and
// keep what they reported, so the row shows it once the callback runs.
func TestTask_NarrationBeforeStartIsHeldNotStarting(t *testing.T) {
	cases := map[string]struct {
		narrate func(*Task)
		held    func(taskSnapshot) bool
	}{
		"Phase":    {func(h *Task) { h.Doing("working") }, func(s taskSnapshot) bool { return s.Phase == "working" }},
		"Progress": {func(h *Task) { h.Progress(1, 2) }, func(s taskSnapshot) bool { return s.Progress.Completed == 1 && s.Progress.Total == 2 }},
		"Bytes":    {func(h *Task) { h.bytes(1, 2) }, func(s taskSnapshot) bool { return s.Progress.Completed == 1 && s.Progress.Total == 2 }},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			out := openRun(Config{Facades: Facades{Stderr: io.Discard}}, tuning{})
			t.Cleanup(func() { _ = out.close() })
			task := out.Task("install")
			c.narrate(task)
			if got := task.snapshot().State; got != pending {
				t.Fatalf("state after %s = %v, want Pending", name, got)
			}
			task.startForTest()
			snap := task.snapshot()
			if snap.State != running || !c.held(snap) {
				t.Fatalf("after start: state %v, snapshot %+v; want Running holding the %s", snap.State, snap, name)
			}
		})
	}
}

// TestTask_LifecycleStatesAreDistinct golden-proves Done/Failed/Blocked/
// Cancelled/NotStarted each render their own distinct glyph and text —
// different causes render differently, never a collapsed generic failure.
func TestTask_LifecycleStatesAreDistinct(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: &buf}}, tuning{color: colorNever})

	succeed(out.Task("done-task"))
	out.Task("failed-task").fail("build broke")
	out.Task("blocked-task").block("needs confirmation")

	seq := out.Sequence("cancel-sequence")
	first, second := seq.Task("first"), seq.Task("second")
	first.cancel("interrupted")
	_ = second // never resolved; Finish's group lifecycle marks it NotStarted

	if err := out.finish(); err != nil {
		t.Log(err)
	}

	got := buf.String()
	for _, want := range []string{
		"✓ done-task",
		"✗ failed-task  build broke",
		"⊘ blocked-task  needs confirmation",
		"■ first   interrupted",
		"- second  not started",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("want %q distinctly rendered, got:\n%s", want, got)
		}
	}
}
