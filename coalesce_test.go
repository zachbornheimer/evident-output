package evo

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/zachbornheimer/evident-output/v2/internal/change"
)

// TestConclusionCoalescing pins the human projection's one omission rule: a
// finished run's trailing conclusion band is suppressed exactly when the rows
// above it already state it, and kept when they do not. The model projection
// never coalesces, so a run whose band was suppressed still carries its
// Conclusion and Changes.
//
// Every case declares the situation it builds (declare, human, dryRun) and the
// fact the renderer must make true of it (omitHuman, headline, witness). No
// case scans the transcript with a matcher of its own: the band either appears
// or it does not.
func TestConclusionCoalescing(t *testing.T) {
	for _, c := range conclusionCases() {
		t.Run(c.name, func(t *testing.T) {
			transcript, out := renderConclusion(t, c)
			assertConclusion(t, transcript, out, c)
		})
	}
}

// conclusionCase is one finished run and the conclusion fact it must show.
type conclusionCase struct {
	name string
	// runName is the subject the run takes in the band and the record.
	runName string
	// human renders the run through the Plain human projection. false runs the
	// default machine projection with the human stream discarded.
	human  bool
	dryRun bool
	// declare is the run's work, in declaration order.
	declare func(*Run)
	// omitHuman is the case's verdict on the rule: the trailing band must be
	// suppressed because the run's own rows already say it.
	omitHuman bool
	// headline is the word this run's conclusion names itself by: the tag of the
	// band when the human projection prints one, and the wording the record
	// carries whether or not it does.
	headline string
	// witness is a fragment of the run's own rows that must still appear. Every
	// omit case needs one, so an empty transcript cannot pass as a suppression.
	witness string
}

func conclusionCases() []conclusionCase {
	return []conclusionCase{
		{
			name:      "single matching change suppresses trailing conclusion",
			runName:   "librarian",
			human:     true,
			omitHuman: true,
			headline:  headlineChanged,
			witness:   "added",
			declare: func(out *Run) {
				out.Task("librarian").Define(engineEffectOf(change.EffectAdd, "file", 1))
			},
		},
		{
			name:      "single matching plan suppresses trailing conclusion",
			runName:   "librarian",
			human:     true,
			dryRun:    true,
			omitHuman: true,
			headline:  headlinePlanned,
			witness:   "[planned]",
			declare: func(out *Run) {
				out.Task("librarian").Define(effectOf(Update, "file", 1))
			},
		},
		{
			name:     "change plus failure keeps conclusion",
			runName:  "librarian",
			human:    true,
			headline: headlineFailed,
			declare: func(out *Run) {
				out.Task("librarian").Define(engineEffectOf(change.EffectAdd, "file", 7))
				out.Task("placement").fail("not writable", On("arr/x"))
			},
		},
		{
			name:     "multiple changes keep conclusion",
			runName:  "tool",
			human:    true,
			headline: headlineChanged,
			declare: func(out *Run) {
				out.Task("files").Define(engineEffectOf(change.EffectAdd, "file", 1))
				out.Task("manifest").Define(effectOf(Update, "entry", 1))
			},
		},
		{
			name:     "subject mismatch keeps conclusion",
			runName:  "tool",
			human:    true,
			headline: headlineChanged,
			declare: func(out *Run) {
				out.Task("other-subject").Define(engineEffectOf(change.EffectAdd, "x", 1))
			},
		},
		{
			name:     "next command keeps conclusion",
			runName:  "tool",
			human:    true,
			headline: headlineChanged,
			witness:  "git",
			declare: func(out *Run) {
				effect := engineEffectOf(change.EffectAdd, "x", 1)
				orderEffectAfterProblem(out.Task("tool"), func(task *Task) {
					task.Problem("working tree state not checked", nextCommand("git", "status"))
				}, effect)
			},
		},
		{
			// The only machine case: the human stream is discarded, so the
			// record's own Conclusion and Changes are the whole observable.
			name:     "json keeps conclusion",
			runName:  "tool",
			headline: headlineChanged,
			declare: func(out *Run) {
				out.Task("tool").Define(engineEffectOf(change.EffectAdd, "x", 1))
			},
		},
		{
			name:      "title without semantic report omits human conclusion",
			runName:   "zq",
			human:     true,
			omitHuman: true,
			headline:  headlineSucceeded,
			witness:   "zq v0.2.14",
			declare: func(out *Run) {
				out.println("zq v0.2.14")
			},
		},
		{
			name:      "single matching item omits repeated conclusion",
			runName:   "database",
			human:     true,
			omitHuman: true,
			headline:  headlineSucceeded,
			witness:   "database",
			declare: func(out *Run) {
				succeed(out.Task("database"))
			},
		},
		{
			name:     "single item for broader subject keeps conclusion",
			runName:  "release v1.4",
			human:    true,
			headline: headlineRefused,
			declare: func(out *Run) {
				out.Task("release signature").block("signature is missing")
			},
		},
		{
			name:     "multiple items keep aggregate conclusion",
			runName:  "repository",
			human:    true,
			headline: headlineSucceeded,
			declare: func(out *Run) {
				succeed(out.Task("working tree"))
				succeed(out.Task("branches"))
			},
		},
	}
}

// renderConclusion finishes one configured Run and returns what its human
// stream received, plus the Run for the facts only the record can show.
func renderConclusion(t *testing.T, c conclusionCase) (string, *Run) {
	t.Helper()
	var buf bytes.Buffer
	stderr := io.Writer(&buf)
	if !c.human {
		stderr = io.Discard
	}
	cfg := Config{Name: c.runName, DryRun: c.dryRun, Facades: Facades{Stderr: stderr}}
	var out *Run
	if c.human {
		cfg.Output = Plain
		out = initRun(cfg, tuning{color: colorNever})
	} else {
		out = initRun(cfg)
	}
	t.Cleanup(func() { _ = out.close() })
	c.declare(out)
	if err := out.finish(); err != nil {
		t.Fatalf("finish: %v\n%s", err, buf.String())
	}
	return buf.String(), out
}

// assertConclusion checks the finished run against the fact its case declares.
func assertConclusion(t *testing.T, transcript string, out *Run, c conclusionCase) {
	t.Helper()
	if c.human {
		band := conclusionLine(c.headline, c.runName)
		if c.omitHuman {
			// A suppression is only honest with the run's own rows still saying
			// what the band would have said.
			if c.witness == "" {
				t.Fatalf("case %s omits the band without a witness", c.name)
			}
			if strings.Contains(transcript, band) {
				t.Fatalf("conclusion %q printed:\n%s", band, transcript)
			}
		} else if !strings.Contains(transcript, band) {
			t.Fatalf("missing conclusion %q:\n%s", band, transcript)
		}
		if c.witness != "" && !strings.Contains(transcript, c.witness) {
			t.Fatalf("missing witness %q:\n%s", c.witness, transcript)
		}
	} else {
		// The model projection never coalesces: the run keeps both the
		// conclusion and the effects the human band would have summarised.
		snap := out.snapshot()
		if snap.Conclusion == nil || len(snap.Changes) != 1 {
			t.Fatalf("machine projection must keep Conclusion and Changes: %#v", snap)
		}
	}
	if got := out.conclusion().headline(); got != c.headline {
		t.Fatalf("conclusion headline = %q, want %q", got, c.headline)
	}
}

// conclusionLine is the human projection's trailing band, CONTRACT §4's
// "[<headline>]  <name>". The renderer exports no flag saying whether it
// coalesced, so asserting that band is how a case says keep or omit.
func conclusionLine(headline, runName string) string {
	return "[" + headline + "]  " + runName
}

// orderEffectAfterProblem declares task's effect only after note has recorded
// the Problem: the ready channel is an order barrier, so the effect's callback
// cannot reach the scheduler before the Problem the case needs is there.
func orderEffectAfterProblem(task *Task, note func(*Task), effect func(context.Context) error) {
	ready := make(chan struct{})
	task.Define(func(ctx context.Context) error {
		<-ready
		return effect(ctx)
	})
	note(task)
	close(ready)
}
