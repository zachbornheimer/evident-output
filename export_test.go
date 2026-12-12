package evo

import (
	"time"

	"github.com/zachbornheimer/evident-output/v2/internal/clock"
	"github.com/zachbornheimer/evident-output/v2/internal/process"
	"github.com/zachbornheimer/evident-output/v2/internal/record"
)

type (
	TestClock       = clock.Fixed
	TestSystemClock = systemClock
	TestRedactor    = process.NoopRedactor
	TestCapture     = record.Capture
)

func DelayForTest(d time.Duration) *time.Duration { return &d }

func KeepLastLinesForTest(n int) captureOption {
	return func(_ *Run, _ string, cfg *record.CaptureConfig) {
		if n > 0 {
			cfg.MaxLines = n
		}
	}
}
