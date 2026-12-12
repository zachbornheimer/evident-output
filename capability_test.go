package evo

import "testing"

// capability_test.go asserts the capability facts production resolves for
// itself: resolveConfig folds Config and tuning into the one config a Run
// reads, and liveSurfaceOf names the terminal it paints on. It can't import
// testkit here (testkit imports evo — an internal evo test importing it back
// would be a cycle), so fakeCapabilityScreen is a minimal inline driver.

type fakeCapabilityScreen struct {
	width, height int
}

func (f *fakeCapabilityScreen) ID() string          { return "fake-capability-screen" }
func (f *fakeCapabilityScreen) Columns() int        { return f.width }
func (f *fakeCapabilityScreen) Rows() int           { return f.height }
func (f *fakeCapabilityScreen) IsInteractive() bool { return true }
func (f *fakeCapabilityScreen) WriteLive(string)    {}
func (f *fakeCapabilityScreen) ClearLive()          {}
func (f *fakeCapabilityScreen) WriteDurable(string) {}
func (f *fakeCapabilityScreen) WriteFinal(string)   {}

func TestCapability_NoColorForcesNone(t *testing.T) {
	cfg := resolveConfig(Config{Output: Plain}, tuning{color: colorNever})
	if !cfg.noColor {
		t.Fatal("NO_COLOR must resolve to a colorless run")
	}
	if !cfg.plain {
		t.Fatal("plain must not paint a live region")
	}
	if ls := liveSurfaceOf(cfg); ls != nil {
		t.Fatalf("plain run kept a live surface: %+v", ls)
	}
}

func TestCapability_FromScreen(t *testing.T) {
	s := &fakeCapabilityScreen{width: 100, height: 40}
	cfg := resolveConfig(Config{Facades: Facades{Terminal: s}}, tuning{})
	ls := liveSurfaceOf(cfg)
	if ls == nil {
		t.Fatalf("no live surface for an interactive screen: %+v", cfg)
	}
	if ls.Columns() != 100 || ls.Rows() != 40 {
		t.Fatalf("%d cols, %d rows", ls.Columns(), ls.Rows())
	}
	if !ls.IsInteractive() {
		t.Fatal("expected an interactive surface")
	}
}
