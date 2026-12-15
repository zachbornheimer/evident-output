package evo

import (
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/zachbornheimer/evident-output/v2/internal/record"
)

var errRunExitedWithoutReturn = errors.New("run callback exited without returning (runtime.Goexit)")

func concludeInterruptible(out *Run, interrupted *atomic.Bool, runErr error) Result {
	cancelled := interrupted.Load()
	if !cancelled && runErr != nil && !out.anyFailed() {
		// A failed task already records the application error; don't add a duplicate row.
		out.end(runErr)
	}
	finishErr := out.finish()
	closeErr := out.close()
	conclusion := out.conclusion()
	// Cancellation keeps its recorded exit status. Otherwise renderer failures
	// discovered while flushing escalate an otherwise successful result.
	if !cancelled && conclusion.exitCode == exitOK && (errors.Is(finishErr, errRenderer) || errors.Is(closeErr, errRenderer)) {
		conclusion.exitCode = exitFailed
	}
	return Result{Conclusion: conclusion, Err: out.resultErr(runErr)}
}

func concludeRunAfterExit(out *Run, interrupted *atomic.Bool, returned bool, runErr error) Result {
	if !returned {
		runErr = errRunExitedWithoutReturn
	}
	return concludeInterruptible(out, interrupted, runErr)
}

// resultErr is Result.Err: what the body returned, the error every failed Task
// returned, joined with every misuse the run recorded.
func (r *Run) resultErr(runErr error) error {
	return joinErrors(runErr, joinErrors(r.failedTaskErrors(), r.allMisuse()))
}

// failedTaskErrors is the error each failed Task's work returned, in
// declaration order. A Task that returned an error and settled Refused,
// Excluded or Cancelled contributes nothing: those are endings, not failures.
func (r *Run) failedTaskErrors() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var errs []error
	for _, t := range r.tasks {
		if err := t.node.Failure(); err != nil && t.node.Rec.State() == failed {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (r *Run) anyFailed() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.tasks {
		if t.node.Rec.State() == failed {
			return true
		}
	}
	return false
}

// rendererError reports a renderer failure as a genuine Run failure (§32.2); nil stays nil.
func rendererError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %v", errRenderer, err)
}

func (r *Run) conclusion() Conclusion {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.rec.Conclusion(); ok {
		return asEvoConclusion(c)
	}
	snap := r.snapshotLocked()
	c := record.InferConclusion(snap)
	r.explainCancellationLocked(&c)
	return asEvoConclusion(c)
}

const cancelCauseUser = "by user"

const cancelCauseClose = "run closed"

// explainCancellationLocked names what interrupted a cancelled run as its Explanation.
func (r *Run) explainCancellationLocked(c *record.Conclusion) {
	if c.Outcome != record.OutcomeCancelled {
		return
	}
	if cause := r.graph.CancelCause(); cause != "" {
		c.Explanation = cause
	}
}
