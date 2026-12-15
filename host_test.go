package evo

import (
	"io"
	"testing"

	"github.com/zachbornheimer/evident-output/v2/internal/record"
)

func TestHostWaitingRestoresPriorPhase(t *testing.T) {
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: io.Discard}}, tuning{})
	t.Cleanup(func() { _ = out.close() })
	task := out.Task("download").Doing("connecting")
	restore := (runHost{out: out}).ShowWaiting(record.TaskID(task.id), "network")
	if restore == nil {
		t.Fatal("waiting on a declared task returned no restore function")
	}
	if got := task.snapshot().Phase; got != "waiting for network" {
		t.Fatalf("waiting phase = %q", got)
	}
	restore()
	if got := task.snapshot().Phase; got != "connecting" {
		t.Fatalf("restored phase = %q, want connecting", got)
	}
}

func TestHostWaitingRestorePreservesNewerPhase(t *testing.T) {
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: io.Discard}}, tuning{})
	t.Cleanup(func() { _ = out.close() })
	task := out.Task("download").Doing("connecting")
	restore := (runHost{out: out}).ShowWaiting(record.TaskID(task.id), "network")
	if restore == nil {
		t.Fatal("waiting on a declared task returned no restore function")
	}
	task.Doing("receiving")
	restore()
	if got := task.snapshot().Phase; got != "receiving" {
		t.Fatalf("phase after stale restore = %q, want receiving", got)
	}
}

func TestHostWaitingIgnoresMissingAndResolvedTasks(t *testing.T) {
	out := openRun(Config{Output: Plain, Facades: Facades{Stderr: io.Discard}}, tuning{})
	t.Cleanup(func() { _ = out.close() })
	host := runHost{out: out}
	if restore := host.ShowWaiting(record.TaskID("missing"), "network"); restore != nil {
		t.Fatal("missing task returned a restore function")
	}
	task := out.Task("download").Doing("connecting")
	restore := host.ShowWaiting(record.TaskID(task.id), "network")
	if restore == nil {
		t.Fatal("waiting on a declared task returned no restore function")
	}
	task.succeed("downloaded")
	before := task.snapshot()
	restore()
	after := task.snapshot()
	if after.Phase != before.Phase || after.State != before.State {
		t.Fatalf("restore changed resolved task: before=%+v after=%+v", before, after)
	}
	if restore := host.ShowWaiting(record.TaskID(task.id), "disk"); restore != nil {
		t.Fatal("resolved task returned a restore function")
	}
}
