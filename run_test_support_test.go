package evo

import (
	"time"

	"github.com/zachbornheimer/evident-output/v2/internal/clock"
	"github.com/zachbornheimer/evident-output/v2/internal/record"
)

// TestClock, DelayForTest and KeepLastLinesForTest are the test seams package evo tests call by name. They live in a
// test file because no package evo_test file calls them, so export_test.go is not where they belong.
type TestClock = clock.Fixed

func DelayForTest(d time.Duration) *time.Duration { return delay(d) }

func KeepLastLinesForTest(n int) captureOption {
	return func(_ *Run, _ string, cfg *record.CaptureConfig) {
		if n > 0 {
			cfg.MaxLines = n
		}
	}
}

// initRun builds a Run
// It lives in a test file because every caller is a package evo test: production never compiles it.
func initRun(cfg Config, t ...tuning) *Run {
	var tune tuning
	if len(t) > 0 {
		tune = t[0]
	}
	return openRun(cfg, tune)
}

// swapLookupEnv replaces the process-environment facade. The test that races it injects a map instead of
// os.Setenv and restores through the returned function.
func swapLookupEnv(fn func(string) string) func() {
	lookupEnvMu.Lock()
	prev := lookupEnvFn
	lookupEnvFn = fn
	lookupEnvMu.Unlock()
	return func() {
		lookupEnvMu.Lock()
		lookupEnvFn = prev
		lookupEnvMu.Unlock()
	}
}
