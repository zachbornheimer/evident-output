package evo

import (
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zachbornheimer/evident-output/v2/internal/project"
)

// errProbe is the failure a probe callback returns — one shared sentinel so
// an assertion can say "the callback's outcome survived", not "some error
// happened".
var errProbe = errors.New("probe failure")

// TestScheduler_P13_FailfInsideDefineDoesNotDoubleResolve pins the P13
// probe: a callback that resolves itself and returns that error is one
// outcome, not two — the scheduler must not re-Fail it or record misuse.
func TestScheduler_P13_FailfInsideDefineDoesNotDoubleResolve(t *testing.T) {
	t.Parallel()
	out := isolatedScheduler(t, 1, io.Discard, false)
	task := out.Task("lint")
	task.Define(func(ctx context.Context) error {
		task.fail("lint failed", Detail(errProbe.Error()))
		return errProbe
	})
	if err := out.finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}

	if got := task.snapshot().State; got != failed {
		t.Fatalf("task state = %v, want Failed", got)
	}
	if err := out.err(); err != nil {
		t.Fatalf("misuse = %v, want none: the callback resolved itself once", err)
	}
	requireConclusion(t, out, headlineFailed)
}

// TestScheduler_P17_PluralizeNeverInflectsAnAlreadyPluralObject pins the
// P17 probe: an Effect's Object is singular and the ledger pluralizes it
// from Quantity, so Pluralize must never inflect a word that is already
// plural ("deleted 1 worktrees"). MCP API-043 flags a plural EffectSpec
// Object literal statically.
func TestScheduler_P17_PluralizeNeverInflectsAnAlreadyPluralObject(t *testing.T) {
	t.Parallel()
	for _, singular := range []string{"worktrees", "children", "logs"} {
		if got := project.Pluralize(3, singular); got != singular {
			t.Fatalf("Pluralize(3, %q) = %q, want it unchanged: already plural", singular, got)
		}
	}
}

// waitBudget bounds a test that would otherwise hang forever on the defect
// it pins. It is a deadlock detector, not a timing dependency: the green
// path never reaches it.
const waitBudget = 5 * time.Second

// withinBudget runs work and fails the test if it has not returned inside
// waitBudget — the shape P15 (hang) and P16 (deadlock) both need.
func withinBudget(t *testing.T, what string, work func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		work()
	}()
	select {
	case <-done:
	case <-time.After(waitBudget):
		t.Fatalf("%s did not return within %s", what, waitBudget)
	}
}

// TestScheduler_P16_NestedWaitAtCeilingCompletes pins the P16 probe: a
// goroutine blocked inside Wait is not doing work, so the concurrency
// ceiling must never be the reason the task it waits on cannot start.
func TestScheduler_P16_NestedWaitAtCeilingCompletes(t *testing.T) {
	t.Parallel()
	out := isolatedScheduler(t, 1, io.Discard, false)
	group := out.Group("setup")

	var innerRan atomic.Bool
	var innerErr error
	outer := group.Task("outer")
	inner := group.Task("inner")
	inner.Define(func(ctx context.Context) error {
		innerRan.Store(true)
		return nil
	})
	outer.Define(func(ctx context.Context) error {
		innerErr = inner.wait()
		return innerErr
	})

	withinBudget(t, "nested Define+Wait at MaxConcurrency 1", func() {
		if err := out.finish(); err != nil {
			t.Errorf("Finish: %v", err)
		}
	})

	if !innerRan.Load() {
		t.Fatal("nested task never ran")
	}
	if innerErr != nil {
		t.Fatalf("inner Wait = %v, want nil", innerErr)
	}
	if got := outer.snapshot().State; got != succeeded {
		t.Fatalf("outer state = %v, want Done", got)
	}
}
