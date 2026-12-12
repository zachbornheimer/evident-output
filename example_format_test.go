package evo

import (
	"fmt"
	"io"

	"github.com/zachbornheimer/evident-output/v2/internal/process"
)

// ExampleRedactor redacts sensitive values before journal, Capture
// retention, and human rendering.
func ExampleRedactor() {
	var r Redactor = process.NoopRedactor{}
	fmt.Println(r.RedactString("token=abc123"))
	// Output:
	// token=abc123
}

// ExampleRedactor_noop leaves strings unchanged — the default Redactor.
func ExampleRedactor_noop() {
	var r Redactor = process.NoopRedactor{}
	fmt.Println(r.RedactString("token=abc123"))
	// Output:
	// token=abc123
}

// ExampleIsCharDevice reports whether w is an interactive character device
// (a real terminal) — false for an ordinary buffer or file.
func ExampleIsCharDevice() {
	fmt.Println(isCharDevice(io.Discard))
	// Output:
	// false
}

// ExampleTruncateNames bounds a name list to visible entries, summarizing
// the rest.
func ExampleTruncateNames() {
	fmt.Println(truncateNames([]string{"main", "dev", "release", "hotfix"}, 2))
	// Output:
	// main, dev … +2 more
}
