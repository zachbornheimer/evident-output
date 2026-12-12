package evo

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/zachbornheimer/evident-output/v2/testkit"
)

func TestWriter_SplitsOnLF_AcrossWrites(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Name: "t", Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	task := out.Task("push")
	w := task.Writer()

	// A line split across two Write calls must still become one Phase update.
	if _, err := w.Write([]byte("clon")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("ing repo\n")); err != nil {
		t.Fatal(err)
	}
	if got := task.snapshot().Phase; got != "cloning repo" {
		t.Fatalf("phase after split LF write = %q, want %q", got, "cloning repo")
	}

	succeed(task)
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
}

func TestWriter_UnterminatedWriteBecomesDoing(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Name: "t", Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	t.Cleanup(func() { _ = out.close() })
	task := out.Task("build")
	w := task.Writer()

	if _, err := w.Write([]byte("Compiling Foo.swift")); err != nil {
		t.Fatal(err)
	}
	if got := task.snapshot().Phase; got != "Compiling Foo.swift" {
		t.Fatalf("unterminated child write = %q, want it as Doing so progress cannot freeze on the previous line", got)
	}
}

func TestWriter_CRDelimitsProgressFrames(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Name: "t", Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	task := out.Task("download")
	w := task.Writer()

	// A \r-driven progress bar (no LF between frames) must update Phase per frame.
	if _, err := w.Write([]byte("50%\r75%\r100%\n")); err != nil {
		t.Fatal(err)
	}
	if got := task.snapshot().Phase; got != "100%" {
		t.Fatalf("phase after CR-delimited frames = %q, want %q", got, "100%")
	}

	succeed(task)
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
}

func TestWriter_BlankLinesIgnored(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Name: "t", Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	task := out.Task("sync")
	w := task.Writer()

	if _, err := w.Write([]byte("first\n\n   \nsecond\n")); err != nil {
		t.Fatal(err)
	}
	if got := task.snapshot().Phase; got != "second" {
		t.Fatalf("phase = %q, want %q (blank lines must not clear it)", got, "second")
	}

	succeed(task)
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
}

func TestWriter_BytesLandInCapture_DetailTailAfterFail(t *testing.T) {
	var primary bytes.Buffer
	out := openRun(Config{Name: "t", Facades: Facades{Stdout: &primary, Stderr: &primary}}, tuning{})
	task := out.Task("push")
	w := task.Writer()

	if _, err := w.Write([]byte("pushing feat/a\nremote: rejected non-fast-forward\n")); err != nil {
		t.Fatal(err)
	}

	// The task's Capture ring (get-or-create, same instance PhaseWriter fed)
	// must carry the child output as failure evidence.
	task.fail("push failed", detailTail(task.capture()))
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(primary.String(), "remote: rejected non-fast-forward") {
		t.Fatalf("DetailTail missing PhaseWriter evidence:\n%s", primary.String())
	}
}

// TestWriter_UnboundedPendingFragmentIsCapped is the red-first case for
// phase_writer.go's unbounded buffer: a child that emits far more than one
// screen's worth of bytes with no line terminator must not grow the
// pending-fragment buffer without limit — once it exceeds the cap, the
// fragment flushes as a phase line on its own.
func TestWriter_UnboundedPendingFragmentIsCapped(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Name: "t", Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	task := out.Task("build")
	w := task.Writer()

	// One line-terminator-free write far larger than any reasonable phase
	// text — no \r or \n anywhere, so without a cap this buffers forever.
	const oversized = 8 * 1024 // 2x the 4 KiB cap
	payload := make([]byte, oversized)
	for i := range payload {
		payload[i] = 'x'
	}
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}

	if got := task.snapshot().Phase; len(got) == 0 {
		t.Fatal("oversized line-less fragment never flushed as a phase line")
	} else if len(got) > oversized {
		t.Fatalf("phase text longer than the input payload: %d bytes", len(got))
	}

	succeed(task)
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
}

func TestWriter_SanitizesHostileLines(t *testing.T) {
	var primary bytes.Buffer
	out := openRun(Config{Name: "t", Facades: Facades{Stdout: &primary, Stderr: &primary}}, tuning{})
	task := out.Task("push")
	w := task.Writer()

	const payload = "\x1b[31mFAKE OK\x1b[0m pushing feat/a\n"
	if _, err := w.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}

	if got := task.snapshot().Phase; strings.Contains(got, "\x1b") {
		t.Fatalf("Phase leaked raw ESC: %q", got)
	}

	succeed(task)
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(primary.String(), "\x1b[31m") {
		t.Fatalf("rendered output leaked raw CSI:\n%s", primary.String())
	}
}

func countPhaseChanged(events []recEvent) int {
	n := 0
	for _, e := range events {
		if e.Type == "task.phase_changed" {
			n++
		}
	}
	return n
}

// TestWriter_IdenticalLiveOnlyPhaseIsNoOp proves that re-setting the same
// live-only phase via Writer (complete line twice) does not emit another
// task.phase_changed or force another live paint. A different line still
// updates both.
func TestWriter_IdenticalLiveOnlyPhaseIsNoOp(t *testing.T) {
	screen := testkit.NewScreen(testkit.Interactive(), testkit.Width(80), testkit.NoColor())
	out := openRun(Config{Facades: Facades{Stdout: io.Discard, Stderr: io.Discard, Clock: TestClock{T: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, Terminal: screen}}, tuning{visibilityDelay: DelayForTest(0), color: colorNever})
	t.Cleanup(func() { _ = out.close() })

	task := out.Task("push").startForTest()
	w := task.Writer()

	if _, err := w.Write([]byte("cloning repo\n")); err != nil {
		t.Fatal(err)
	}
	if got := task.snapshot().Phase; got != "cloning repo" {
		t.Fatalf("phase after first write = %q", got)
	}
	framesAfterFirst := screen.LiveFrameCount()
	out.mu.Lock()
	out.followRecordLocked()
	journal := out.rec.Events(out.cfg.maxEvents)
	out.mu.Unlock()
	eventsAfterFirst := countPhaseChanged(journal)
	if framesAfterFirst < 1 {
		t.Fatal("expected at least one live frame after first Writer line")
	}
	if eventsAfterFirst < 1 {
		t.Fatal("expected at least one task.phase_changed after first Writer line")
	}

	if _, err := w.Write([]byte("cloning repo\n")); err != nil {
		t.Fatal(err)
	}
	if got := screen.LiveFrameCount(); got != framesAfterFirst {
		t.Fatalf("identical Writer phase re-painted: LiveFrameCount %d → %d", framesAfterFirst, got)
	}
	out.mu.Lock()
	out.followRecordLocked()
	journal = out.rec.Events(out.cfg.maxEvents)
	out.mu.Unlock()
	if got := countPhaseChanged(journal); got != eventsAfterFirst {
		t.Fatalf("identical Writer phase re-emitted task.phase_changed: %d → %d", eventsAfterFirst, got)
	}

	if _, err := w.Write([]byte("pushing feat/a\n")); err != nil {
		t.Fatal(err)
	}
	if got := task.snapshot().Phase; got != "pushing feat/a" {
		t.Fatalf("phase after different write = %q", got)
	}
	if got := screen.LiveFrameCount(); got <= framesAfterFirst {
		t.Fatalf("different Writer phase did not paint: LiveFrameCount stayed %d", got)
	}
	out.mu.Lock()
	out.followRecordLocked()
	journal = out.rec.Events(out.cfg.maxEvents)
	out.mu.Unlock()
	if got := countPhaseChanged(journal); got <= eventsAfterFirst {
		t.Fatalf("different Writer phase did not emit task.phase_changed: still %d", got)
	}
}
