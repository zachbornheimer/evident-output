package evo

import (
	"testing"
)

// TestInit_ZeroArgs_BuildsOrdinaryDefault is I9: openRun(Config{}, tuning{}) (zero args)
// builds an ordinary default instance — construct.go's zero-config doc
// example (`out := openRun(Config{}, tuning{})`) is real, not a Config{} literal in
// disguise. This test's mere compilation is most of the proof.
func TestInit_ZeroArgs_BuildsOrdinaryDefault(t *testing.T) {
	out := openRun(Config{}, tuning{})
	if out == nil {
		t.Fatal("openRun(Config{}, tuning{}) = nil")
	}
	if err := out.finish(); err != nil {
		t.Fatal(err)
	}
}
