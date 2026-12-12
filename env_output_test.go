package evo

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func withLookupEnv(t *testing.T, env map[string]string) {
	t.Helper()
	lookupEnvMu.Lock()
	prev := lookupEnvFn
	lookupEnvFn = func(key string) string {
		if env == nil {
			return ""
		}
		return env[key]
	}
	lookupEnvMu.Unlock()
	t.Cleanup(func() {
		lookupEnvMu.Lock()
		lookupEnvFn = prev
		lookupEnvMu.Unlock()
	})
}

func markTTY(t *testing.T, w io.Writer) {
	t.Helper()
	t.Cleanup(markWriterAsCharDevice(w))
}

func hasHumanGlyphs(s string) bool {
	return strings.ContainsAny(s, "✓✗⚠⊘") || strings.Contains(s, "\x1b[")
}

func hasLiveRegion(s string) bool {
	return strings.Contains(s, "\x1b[?25") || strings.Contains(s, "\x1b[2K")
}

func isolatedInit(t *testing.T, cfg Config, tn tuning) *Run {
	t.Helper()
	out := openRun(cfg, tn)
	t.Cleanup(func() { _ = out.close() })
	return out
}

func TestEVOOutput_Plain_NoLiveRegionOnTTYShapedWriter(t *testing.T) {
	withLookupEnv(t, map[string]string{"EVO_OUTPUT": "plain"})
	var buf bytes.Buffer
	markTTY(t, &buf)
	out := isolatedInit(t, Config{Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{visibilityDelay: delay(0)})
	succeed(out.Task("scan").Doing("walk"), "ok")
	_ = out.finish()
	if hasLiveRegion(buf.String()) {
		t.Fatalf("EVO_OUTPUT=plain must not open a live region on a TTY-shaped writer:\n%q", buf.String())
	}
}

// EVO_OUTPUT=json selects the run document when the
// caller chose no Output: the one machine document that carries every
// structured Fact, disposition and Problem (E-090).
func TestEVOOutput_JSON_FinishWritesRunDocument(t *testing.T) {
	withLookupEnv(t, map[string]string{"EVO_OUTPUT": "json"})
	var buf bytes.Buffer
	out := isolatedInit(t, Config{Facades: Facades{Stdout: &buf, Stderr: io.Discard}}, tuning{})
	succeed(out.Task("scan"), "ok")
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	var doc struct {
		Object        string `json:"object"`
		SchemaVersion string `json:"schema_version"`
	}
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("Finish must write one run document: %v\n%s", err, got)
	}
	if doc.Object != "evo.run" || doc.SchemaVersion == "" {
		t.Fatalf("EVO_OUTPUT=json wrote %q schema %q, want an evo.run document", doc.Object, doc.SchemaVersion)
	}
	if hasHumanGlyphs(got) {
		t.Fatalf("json stdout must not carry human glyphs:\n%s", got)
	}
}

// EVO_OUTPUT=jsonl selects the event stream.
func TestEVOOutput_JSONL_WritesEventLines(t *testing.T) {
	withLookupEnv(t, map[string]string{"EVO_OUTPUT": "jsonl"})
	var buf bytes.Buffer
	out := isolatedInit(t, Config{Facades: Facades{Stdout: &buf, Stderr: io.Discard}}, tuning{})
	succeed(out.Task("scan"), "ok")
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(buf.String())
	if got == "" {
		t.Fatal("jsonl wrote nothing")
	}
	var sawTaskDone bool
	for line := range strings.SplitSeq(got, "\n") {
		var ev struct {
			Object  string         `json:"object"`
			Type    string         `json:"type"`
			Payload map[string]any `json:"payload"`
		}
		if err := json.Unmarshal([]byte(line), &ev); err != nil || ev.Object != "evo.event" {
			t.Fatalf("jsonl line is not an evo.event (%v):\n%s", err, line)
		}
		if ev.Type == "task.finished" && ev.Payload["outcome"] == string(Succeeded) {
			sawTaskDone = true
		}
		if hasHumanGlyphs(line) {
			t.Fatalf("jsonl line carries human glyphs: %s", line)
		}
	}
	if !sawTaskDone {
		t.Fatalf("jsonl missing a task.finished succeeded event:\n%s", got)
	}
}

func TestEVOOutput_HumanDoesNotOverrideExplicitPlain(t *testing.T) {
	withLookupEnv(t, map[string]string{"EVO_OUTPUT": "human"})
	var buf bytes.Buffer
	markTTY(t, &buf)
	out := isolatedInit(t, Config{Output: Plain, Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{visibilityDelay: delay(0)})
	succeed(out.Task("scan").Doing("walk"), "ok")
	_ = out.finish()
	if hasLiveRegion(buf.String()) {
		t.Fatalf("Config.Plain: true must not be overridden by EVO_OUTPUT=human:\n%q", buf.String())
	}
}

func TestEVOOutput_NoColorStillDisablesColor(t *testing.T) {
	withLookupEnv(t, map[string]string{"NO_COLOR": "1"})
	var buf bytes.Buffer
	markTTY(t, &buf)
	out := isolatedInit(t, Config{Output: Plain, Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	succeed(out.Task("ok"))
	out.Task("bad").fail("x")
	_ = out.finish()
	if strings.Contains(buf.String(), "\x1b[") {
		t.Fatalf("NO_COLOR must still disable color on a TTY-shaped writer:\n%q", buf.String())
	}
}

func TestEVOVerbose_OneProjectsVerboseMessages(t *testing.T) {
	withLookupEnv(t, map[string]string{"EVO_VERBOSE": "1"})
	var buf bytes.Buffer
	out := isolatedInit(t, Config{Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	out.atForTest(visibilityVerbose).println("hidden detail")
	_ = out.finish()
	if !strings.Contains(buf.String(), "hidden detail") {
		t.Fatalf("EVO_VERBOSE=1 must project verbose messages:\n%s", buf.String())
	}
}

func TestEVODebug_DebugLevelSurfacesJournal(t *testing.T) {
	withLookupEnv(t, map[string]string{"EVO_DEBUG": "debug"})
	var buf bytes.Buffer
	out := isolatedInit(t, Config{Facades: Facades{Stdout: &buf, Stderr: &buf}}, tuning{})
	out.debugForTest("trace-visible")
	succeed(out.Task("ok"))
	_ = out.finish()
	if !strings.Contains(buf.String(), "trace-visible") {
		t.Fatalf("EVO_DEBUG=debug must surface Debug journal:\n%s", buf.String())
	}
}
