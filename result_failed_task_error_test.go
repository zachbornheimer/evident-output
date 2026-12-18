package evo_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	evo "github.com/zachbornheimer/evident-output/v2"
)

// TestResultErrCarriesAFailedTasksError pins CONTRACT.md §7: Result.Err carries
// the error a failed Task's callback returned, so an embedding caller can match
// it with errors.Is instead of retaining a copy beside the run.
func TestResultErrCarriesAFailedTasksError(t *testing.T) {
	sentinel := errors.New("sync the remote failed")
	run := executeContract(context.Background(), t, evo.Config{Name: "failed task"},
		func(_ context.Context, r *evo.Run) error {
			r.Task("sync").Define(func(context.Context) error { return sentinel })
			return nil
		})
	if got := run.Result.Conclusion.Outcome; got != evo.Outcome(evo.Failed) {
		t.Fatalf("Conclusion.Outcome = %q, want %q", got, evo.Failed)
	}
	if !errors.Is(run.Result.Err, sentinel) {
		t.Errorf("Result.Err = %v, want it to carry the failed Task's error %q", run.Result.Err, sentinel)
	}
}

// TestResultErrNamesEveryFailedTaskInDeclarationOrder pins the join order:
// every failed Task contributes its own error, the first declared first.
func TestResultErrNamesEveryFailedTaskInDeclarationOrder(t *testing.T) {
	first := errors.New("first install failed")
	second := errors.New("second install failed")
	run := executeContract(context.Background(), t, evo.Config{Name: "failed tasks"},
		func(_ context.Context, r *evo.Run) error {
			r.Task("first").Define(func(context.Context) error { return first })
			r.Task("second").Define(func(context.Context) error { return second })
			return nil
		})
	err := run.Result.Err
	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Fatalf("Result.Err = %v, want it to carry both failed Tasks' errors", err)
	}
	text := err.Error()
	if strings.Index(text, first.Error()) > strings.Index(text, second.Error()) {
		t.Errorf("Result.Err = %q, want the first-declared Task's error first", text)
	}
}

// TestResultErrOmitsAnEndingThatIsNotAFailure pins the boundary: a Task that
// ended Refused chose not to run, so its reason stays out of Result.Err.
func TestResultErrOmitsAnEndingThatIsNotAFailure(t *testing.T) {
	run := executeContract(context.Background(), t, evo.Config{Name: "refused task"},
		func(_ context.Context, r *evo.Run) error {
			r.Task("publish").Define(func(context.Context) error { return evo.Refuse("no remote") })
			return nil
		})
	if run.Result.Err != nil {
		t.Errorf("Result.Err = %v, want nil: a Refused Task is an ending, not a failure", run.Result.Err)
	}
}
