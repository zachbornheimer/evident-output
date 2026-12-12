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

// errResultReported marks a command that already wrote its own result, so report
// ends with the failure status without printing anything more.
var errResultReported = errors.New("evident-output: result already reported")

type command struct {
	name  string
	usage string
	run   func(args []string) error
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

// printUsage writes one command's line, or every line when name is unknown.
func printUsage(w io.Writer, name string) error {
	if c, ok := commandNamed(name); ok {
		_, err := fmt.Fprintln(w, c.usage)
		return err
	}
	if _, err := fmt.Fprintln(w, usageSummary()); err != nil {
		return err
	}
	for _, c := range commands {
		if _, err := fmt.Fprintln(w, c.usage); err != nil {
			return err
		}
	}
	return nil
}

// writeJSON writes v as an indented JSON document, the framing every
// machine-readable page uses.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// report is the one exit-status rule: nil means success, the reported sentinel
// means failure without printing, anything else prints and fails.
func report(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errResultReported):
		return 1
	default:
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
}

// printVersion writes the one version line, for the flag path and the version
// command alike.
func printVersion(w io.Writer) error {
	_, err := fmt.Fprintf(w, "evident-output %s\n", resolvedVersion())
	return err
}

// dispatch routes args to the command that names them and reports its result.
func dispatch(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, usageSummary())
		return 2
	}
	name, rest := args[0], args[1:]
	switch {
	case name == "--version" || name == "-version":
		return report(printVersion(os.Stdout))
	case name == "help" || name == "-h" || name == "--help":
		return report(printUsage(os.Stdout, ""))
	case len(rest) > 0 && (rest[0] == "-h" || rest[0] == "--help"):
		return report(printUsage(os.Stdout, name))
	}
	c, ok := commandNamed(name)
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n", name)
		return 2
	}
	return report(c.run(rest))
}

func main() { os.Exit(dispatch(os.Args[1:])) }

func cmdVersion([]string) error {
	return printVersion(os.Stdout)
}

func cmdAdopt(args []string) error {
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
	return writeJSON(os.Stdout, page)
}

func cmdReview(args []string) error {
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
	if err := writeJSON(os.Stdout, res); err != nil {
		return err
	}
	if res.RecheckRequired {
		return errResultReported
	}
	return nil
}

func cmdPreview(args []string) error {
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
	return writeJSON(os.Stdout, map[string]any{"profiles": profiles})
}

// renderPreview renders the sample run whose profiles the preview page reports.
func renderPreview(subject, item, state string) (string, error) {
	var out bytes.Buffer
	res := evo.Execute(context.Background(), evo.Config{
		Name:    subject,
		Output:  evo.Plain,
		Facades: evo.Facades{Stdout: &out},
	}, func(ctx context.Context, r *evo.Run) error {
		task := r.Task(item)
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
	if res.Err != nil {
		return "", res.Err
	}
	return out.String(), nil
}

func cmdExplain(args []string) error {
	if len(args) < 1 {
		return writeJSON(os.Stdout, map[string]any{"guides": catalog.All()})
	}
	if r, ok := rules.Explain(args[0]); ok {
		return writeJSON(os.Stdout, r)
	}
	if r, ok := rules.RetiredRuleByID(args[0]); ok {
		return writeJSON(os.Stdout, map[string]any{"retired": r})
	}
	return fmt.Errorf("unknown rule %q", args[0])
}
