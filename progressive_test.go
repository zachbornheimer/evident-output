package evo

import (
	"bytes"
	"io"
	"log/slog"
	"strings"
	"testing"

	renderplain "github.com/zachbornheimer/evident-output/v2/internal/project/plain"
	"github.com/zachbornheimer/evident-output/v2/testkit"
)

// Terminal outcomes must stream as they resolve — not sit in a buffer until Finish.
// Spec §1 defining interaction + §17.5 "render immediately for terminal outcomes".
func TestProgressive_ItemResolutionsStreamBeforeFinish(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: &buf}}, tuning{color: colorNever})
	t.Cleanup(func() { _ = out.close() })

	a := out.Task("working tree")
	b := out.Task("branches")

	succeed(a)
	// After first resolve, human stream already has the line (fmt-like).
	if !strings.Contains(buf.String(), "working tree") {
		t.Fatalf("expected working tree line before Finish; buf=%q", buf.String())
	}
	beforeBranches := buf.String()

	// The NextCommand option attaches the remedy to the Problem; it is
	// surfaced once at Finish's conclusion (deduplicated across every task) —
	// not a per-row stream, unlike the terminal outcome and its Problem
	// evidence above.
	b.block("local-only", On("feat/x"), count(1),
		nextCommand("git", "push", "-u", "origin", "feat/x"))

	afterBranches := buf.String()
	if !strings.Contains(afterBranches, "branches") {
		t.Fatalf("expected branches line before Finish; buf=%q", afterBranches)
	}
	if !strings.Contains(afterBranches, "local-only") {
		t.Fatalf("expected problem evidence before Finish; buf=%q", afterBranches)
	}
	if afterBranches == beforeBranches {
		t.Fatal("branches resolve did not append progressive output")
	}
	if strings.Contains(afterBranches, "[refused]") {
		t.Fatalf("conclusion must not appear before Finish; buf=%q", afterBranches)
	}

	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
	final := buf.String()
	if !strings.Contains(final, "[refused]") {
		t.Fatalf("Finish should stream conclusion; buf=%q", final)
	}
	if !strings.Contains(final, "git push") {
		t.Fatalf("expected NextCommand in the Finish conclusion; buf=%q", final)
	}
	// Full snapshot still available for machines. FinalPlain is unexported
	// (C8); reconstruct the same text RenderPlain produces.
	rendered := renderplain.Plain(out.snapshot(), 80, true, false, glyphsUnicode)
	if plain := rendered; !strings.Contains(plain, "working tree") || !strings.Contains(plain, "[refused]") {
		t.Fatalf("final plain incomplete:\n%s", plain)
	}
}

func TestProgressive_LineStreamsImmediately(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: &buf}}, tuning{color: colorNever})
	t.Cleanup(func() { _ = out.close() })

	out.println("Dry-run: no changes will be made.")
	if got := buf.String(); !strings.Contains(got, "Dry-run") {
		t.Fatalf("Line buffered until Finish: %q", got)
	}
	_ = out.finish()
}

func TestProgressive_NoDoublePrintOnFinish(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: &buf}}, tuning{color: colorNever})
	t.Cleanup(func() { _ = out.close() })
	succeed(out.Task("once"))
	_ = out.finish()
	if n := strings.Count(buf.String(), "once"); n != 1 {
		t.Fatalf("item printed %d times, want 1:\n%s", n, buf.String())
	}
}

// Interactive + progressive items: Finish must not re-dump the full report
// (empty WriteFinal residual used to fall back to renderPlain → double print).
//
// TestProgressive_InteractiveNoDoublePrint pinned H.17 (a standalone Task
// stays pinned in the live ticker and is presented exactly once, by
// WriteFinal, at Finish) until release-gate round 5 finding 3: that deferral
// let a later Println/Confirm prompt render above a task that had already
// resolved, since only Println's own durable write happened immediately.
// The contract is now row-then-line — a resolved task commits to durable
// scrollback the instant it resolves (commitResolvedTaskLocked), same as a
// Confirm gate always did. WriteFinal must still never re-dump it: exactly
// one presentation total, now at resolution time instead of at Finish.
func TestProgressive_InteractiveNoDoublePrint(t *testing.T) {
	screen := testkit.NewScreen(testkit.Interactive(), testkit.Width(80), testkit.NoColor())
	var primary bytes.Buffer
	out := openRun(Config{Facades: Facades{Stderr: &primary, Terminal: screen}}, tuning{visibilityDelay: DelayForTest(0), color: colorNever})
	t.Cleanup(func() { _ = out.close() })

	succeed(out.Task("working tree"))
	out.Task("branches").block("local-only")
	_ = out.finish()

	// Durable evidence streams immediately, at resolution — not deferred to Finish.
	var durable strings.Builder
	for _, op := range screen.Operations() {
		if op.Kind == "durable" {
			durable.WriteString(op.Text)
		}
	}
	if d := durable.String(); !strings.Contains(d, "working tree") || !strings.Contains(d, "branches") {
		t.Fatalf("standalone tasks must stream durably at resolution:\n%s", d)
	}
	// WriteFinal never re-dumps an already-committed task: conclusion only.
	final := screen.FinalText()
	if strings.Contains(final, "working tree") || strings.Contains(final, "branches") {
		t.Fatalf("WriteFinal re-dumped an already-committed task:\n%s", final)
	}
	if !strings.Contains(final, "[refused]") {
		t.Fatalf("WriteFinal missing conclusion:\n%s", final)
	}
	// Primary residual: conclusion only (no second task dump).
	got := primary.String()
	if strings.Count(got, "working tree") != 0 {
		t.Fatalf("primary residual re-printed tasks:\n%s", got)
	}
	if !strings.Contains(got, "[refused]") {
		t.Fatalf("primary residual missing conclusion:\n%s", got)
	}
}

func TestProgressive_DebugStreamsOnce(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Debug: slog.LevelDebug, Output: Plain, Facades: Facades{Stdout: io.Discard, Stderr: &buf}}, tuning{color: colorNever})
	out.dropDiagnosticForTest()
	t.Cleanup(func() { _ = out.close() })
	out.debugForTest("cache warm", field{Key: "dir", Value: "/tmp/x"})
	before := buf.String()
	if !strings.Contains(before, "[DEBUG] cache warm") {
		t.Fatalf("debug not streamed immediately: %q", before)
	}
	_ = out.finish()
	if n := strings.Count(buf.String(), "[DEBUG] cache warm"); n != 1 {
		t.Fatalf("debug printed %d times, want 1:\n%s", n, buf.String())
	}
}

func TestProgressive_ColorOnImmediateResolve(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: &buf}}, tuning{color: colorAlways})
	t.Cleanup(func() { _ = out.close() })
	succeed(out.Task("working tree"))
	if !strings.Contains(buf.String(), "\x1b[32m") {
		t.Fatalf("progressive OK must be green immediately:\n%q", buf.String())
	}
	out.Task("bad").fail("nope")
	if !strings.Contains(buf.String(), "\x1b[31m") {
		t.Fatalf("progressive Fail must be red immediately:\n%q", buf.String())
	}
	_ = out.finish()
}

// Flushing: progressive writes should not sit in a *bufio.Writer until Finish.
func TestProgressive_FlushesBufferedWriters(t *testing.T) {
	// bytes.Buffer has no Flush; use a thin flusher wrapper.
	var inner bytes.Buffer
	w := &flushBuffer{Buffer: &inner}
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: w}}, tuning{color: colorNever})
	t.Cleanup(func() { _ = out.close() })

	succeed(out.Task("a"))
	if w.flushCount == 0 {
		t.Fatal("expected Flush after progressive item write")
	}
	if !strings.Contains(inner.String(), "a") {
		t.Fatalf("flushed content missing item: %q", inner.String())
	}
	_ = out.finish()
}

type flushBuffer struct {
	*bytes.Buffer
	flushCount int
}

func (f *flushBuffer) Flush() error {
	f.flushCount++
	return nil
}
