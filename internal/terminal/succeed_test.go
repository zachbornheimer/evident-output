package terminal_test

import (
	"context"

	evo "github.com/zachbornheimer/evident-output/v2"
)

// succeed resolves task through the 2.0 success path — summary as its
// optional result metadata (Task.Summary), then an empty Define whose
// completion the enclosing evo.Execute waits out, so the row is terminal
// when succeed returns.
func succeed(task *evo.Task, summary ...string) {
	if len(summary) > 0 {
		task.Summary(summary[0])
	}
	task.Define(func(context.Context) error { return nil })
}
