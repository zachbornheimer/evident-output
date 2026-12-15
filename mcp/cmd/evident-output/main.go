// Command evident-output provides review/preview/explain CLI parity with MCP tools.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/adopt"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/catalog"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/preview"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/review"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/rules"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/buildversion"
	evo "github.com/zachbornheimer/evident-output/v2"
)

// Version is injected at build time via -ldflags "-X main.Version=...".
var Version = buildversion.Unset

func resolvedVersion() string {
	return buildversion.Resolve(Version, buildversion.PublishedRelease, debug.ReadBuildInfo)
}

const (
	usageAdopt    = "usage: evident-output adopt [--cursor=PATH] [--limit=N] <dir>"
	usageReview   = "usage: evident-output review <file.go|dir>"
	usagePreview  = "usage: evident-output preview [--subject=NAME] [--item=NAME] [--state=ok|blocked|failed]"
	usageExplain  = "usage: evident-output explain [RULE_ID]"
	usageContract = "usage: evident-output contract [--dir PATH]"
	usageVersion  = "usage: evident-output version"
)

// errResultReported marks a command that already wrote its own result, so the
// run ends refused without printing anything more.
var errResultReported = errors.New("evident-output: result already reported")

// command is one subcommand: its name, the line stating its use, and the
// operation it runs against the live run. A command returns an error instead of
// ending the run, so the run's Conclusion — and the process exit code Evo
// derives from it — stays the one owner of the status.
type command struct {
	name  string
	usage string
	run   func(ctx context.Context, r *evo.Run, args []string) error
}

var commands = []command{
	{"adopt", usageAdopt, cmdAdopt},
	{"review", usageReview, cmdReview},
	{"preview", usagePreview, cmdPreview},
	{"explain", usageExplain, cmdExplain},
	{"contract", usageContract, cmdContract},
	{"version", usageVersion, cmdVersion},
}

func commandNamed(name string) (command, bool) {
	for _, c := range commands {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

// usageSummary states the whole surface on one line.
func usageSummary() string {
	names := make([]string, 0, len(commands))
	for _, c := range commands {
		names = append(names, c.name)
	}
	return "usage: evident-output <" + strings.Join(names, "|") + "> [args…]"
}

// usageText states one command's line, or every line when name is unknown.
func usageText(name string) string {
	var b strings.Builder
	if c, ok := commandNamed(name); ok {
		fmt.Fprintln(&b, c.usage)
		return b.String()
	}
	fmt.Fprintln(&b, usageSummary())
	for _, c := range commands {
		fmt.Fprintln(&b, c.usage)
	}
	return b.String()
}

// versionLine is the one version line, for the flag path and the version
// command alike.
func versionLine() string {
	return "evident-output " + resolvedVersion() + "\n"
}

// writeText writes the CLI's human text to the run's own stdout payload. Evo's
// decorated presentation is not part of this program's output, so the payload is
// where the CLI's own text belongs.
func writeText(r *evo.Run, text string) error {
	_, err := fmt.Fprint(r.ResultWriter(), text)
	return err
}

// writeJSON writes v as an indented JSON document, the framing every
// machine-readable page uses.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// report maps a command's result to the run's ending: nil succeeds; the reported
// sentinel already wrote its verdict, so the run is refused without printing; any
// other error is printed to stderr and refuses the run.
func report(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errResultReported):
		return evo.Refuse("result already reported")
	default:
		fmt.Fprintln(os.Stderr, err)
		return evo.Refuse(err.Error())
	}
}

// run maps the process arguments to a command and its result to the run's
// ending: a missing or unknown command fails (exit 2), anything a command
// reports refuses (exit 1), and a help or version line succeeds (exit 0).
func run(ctx context.Context, r *evo.Run) error {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, usageSummary())
		return evo.Fail(usageSummary())
	}
	name, rest := args[0], args[1:]
	switch {
	case name == "--version" || name == "-version":
		return writeText(r, versionLine())
	case name == "help" || name == "-h" || name == "--help":
		return writeText(r, usageText(""))
	case len(rest) > 0 && (rest[0] == "-h" || rest[0] == "--help"):
		return writeText(r, usageText(name))
	}
	c, ok := commandNamed(name)
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n", name)
		return evo.Fail(usageSummary())
	}
	return report(c.run(ctx, r, rest))
}

// main runs the CLI as an Evo program: Evo owns the run and derives the process
// exit code (0 succeeded, 1 refused, 2 failed) that os.Exit reports. The CLI
// writes its machine pages to the run's stdout payload and its diagnostics to
// stderr; Evo's own decorated presentation is not part of this program's output,
// so the run's presentation sink is unused.
func main() {
	cfg := evo.Config{
		Name:    "evident-output",
		Output:  evo.Plain,
		Facades: evo.Facades{Stderr: io.Discard},
	}
	os.Exit(evo.Main(cfg, run))
}

func cmdVersion(_ context.Context, r *evo.Run, _ []string) error {
	return writeText(r, versionLine())
}

func cmdAdopt(_ context.Context, r *evo.Run, args []string) error {
	flags := flag.NewFlagSet("adopt", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	cursor := flags.String("cursor", "", "resume from the cursor a previous page returned")
	limit := flags.Int("limit", 0, "maximum findings per page")
	if err := flags.Parse(args); err != nil {
		return errors.New(usageAdopt)
	}
	if flags.NArg() != 1 {
		return errors.New(usageAdopt)
	}
	page, err := adopt.InventoryPage(flags.Arg(0), adopt.InventoryOptions{Cursor: *cursor, Limit: *limit})
	if err != nil {
		return err
	}
	return writeJSON(r.ResultWriter(), page)
}

func cmdReview(_ context.Context, r *evo.Run, args []string) error {
	if len(args) < 1 {
		return errors.New(usageReview)
	}
	path := filepath.Clean(args[0])
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	var res review.Result
	if info.IsDir() {
		res, err = review.GoDirectory(path)
		if err != nil {
			return err
		}
	} else {
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		res = review.GoSource(filepath.Base(path), string(raw))
	}
	if err := writeJSON(r.ResultWriter(), res); err != nil {
		return err
	}
	if res.RecheckRequired {
		return errResultReported
	}
	return nil
}

func cmdPreview(_ context.Context, r *evo.Run, args []string) error {
	flags := flag.NewFlagSet("preview", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	subject := flags.String("subject", "demo", "subject the preview names")
	item := flags.String("item", "status", "task the preview declares")
	state := flags.String("state", "ok", "ending the preview renders: ok, blocked or failed")
	if err := flags.Parse(args); err != nil {
		return errors.New(usagePreview)
	}
	if flags.NArg() != 0 {
		return errors.New(usagePreview)
	}
	rendered, err := renderPreview(*subject, *item, *state)
	if err != nil {
		return err
	}
	profiles := preview.DefaultProfiles(rendered)
	return writeJSON(r.ResultWriter(), map[string]any{"profiles": profiles})
}

// renderPreview renders the sample run whose profiles the preview page reports.
// The sample's ending is the page's content, not this command's status: a
// preview renders `failed` and `blocked` as faithfully as `ok`, so the sample
// run's own ending is deliberately not reported.
func renderPreview(subject, item, state string) (string, error) {
	var out bytes.Buffer
	evo.Execute(context.Background(), evo.Config{
		Name:    subject,
		Output:  evo.Plain,
		Facades: evo.Facades{Stdout: &out},
	}, func(_ context.Context, sample *evo.Run) error {
		task := sample.Task(item)
		switch state {
		case "blocked":
			task.Define(func(context.Context) error { return evo.Refuse("blocked for preview") })
		case "failed":
			task.Define(func(context.Context) error { return evo.Fail("failed for preview") })
		default:
			task.Define(func(context.Context) error { return nil })
		}
		return nil
	})
	return out.String(), nil
}

func cmdExplain(_ context.Context, r *evo.Run, args []string) error {
	if len(args) < 1 {
		return writeJSON(r.ResultWriter(), map[string]any{"guides": catalog.All()})
	}
	if rule, ok := rules.Explain(args[0]); ok {
		return writeJSON(r.ResultWriter(), rule)
	}
	if retired, ok := rules.RetiredRuleByID(args[0]); ok {
		return writeJSON(r.ResultWriter(), map[string]any{"retired": retired})
	}
	return fmt.Errorf("unknown rule %q", args[0])
}
