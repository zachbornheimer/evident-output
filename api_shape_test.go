package evo

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestRunDocumentNamesSchemaVersion(t *testing.T) {
	out := openRun(Config{Facades: Facades{Stderr: io.Discard}}, tuning{})
	t.Cleanup(func() { _ = out.close() })

	succeed(out.Task("a"))
	_ = out.finish()

	doc := out.runDocument(t)
	if !strings.Contains(string(doc), "schema_version") {
		t.Fatalf("run document missing schema_version: %s", doc)
	}
}

func TestDonefIsTaskSummary(t *testing.T) {
	out := openRun(Config{Facades: Facades{Stderr: io.Discard}}, tuning{})
	t.Cleanup(func() { _ = out.close() })

	succeed(out.Task("t"), "n=3")

	if got := out.snapshot().Tasks[0].Summary; got != "n=3" {
		t.Fatalf("Summary = %q, want %q", got, "n=3")
	}
}

func TestLaterProgressReplacesEarlier(t *testing.T) {
	out := openRun(Config{Facades: Facades{Stderr: io.Discard}}, tuning{})
	t.Cleanup(func() { _ = out.close() })

	out.Task("t").Progress(3, 10).bytes(100, 200)

	got := out.snapshot().Tasks[0].Progress
	if got.Kind != bytesKind || got.Total != 200 {
		t.Fatalf("Progress = %+v, want bytes total 200", got)
	}
}

func TestPlainNamesDeclaredTasks(t *testing.T) {
	var buf bytes.Buffer
	out := openRun(Config{Name: "repo", Output: Plain, Facades: Facades{Stderr: &buf}}, tuning{color: colorNever})
	t.Cleanup(func() { _ = out.close() })

	succeed(out.Task("working tree"))
	succeed(out.Task("scan").Doing("walk"), "done")
	g := out.Group("deps")
	succeed(g.Task("a"), "ok")
	succeed(g.Task("b"), "ok")
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}

	text := buf.String()
	for _, name := range []string{"working tree", "scan", "✓ a", "✓ b"} {
		if !strings.Contains(text, name) {
			t.Fatalf("plain text missing %q:\n%s", name, text)
		}
	}
}
