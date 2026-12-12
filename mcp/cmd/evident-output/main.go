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
	"io/fs"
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

// usageCommand lists every command; each command's line is stated by its table entry.
var usageCommand = "usage: evident-output <" + strings.Join(commandNames(), "|") + "> [args…]"

const (
	usageAdopt    = "usage: evident-output adopt [--cursor=PATH] [--limit=N] <dir>"
	usageReview   = "usage: evident-output review <file.go|dir>"
	usagePreview  = "usage: evident-output preview [--subject=NAME] [--item=NAME] [--state=ok|blocked|failed]"
	usageExplain  = "usage: evident-output explain [RULE_ID]"
	usageContract = "usage: evident-output contract [--dir PATH]"
	usageVersion  = "usage: evident-output version"
)

// errResultReported marks a command that already wrote its own result, so run
// ends with the failure status without printing anything more.
var errResultReported = errors.New("evident-output: result already reported")

// command is one subcommand: its name, the line stating its use, and the
// operation it runs. A command returns an error instead of exiting.
type command struct {
	name  string
	usage string
	run   func(args []string) error
}

// commands lists every subcommand in help order.
var commands = []command{
	{"adopt", usageAdopt, cmdAdopt},
	{"review", usageReview, cmdReview},
	{"preview", usagePreview, cmdPreview},
	{"explain", usageExplain, cmdExplain},
	{"contract", usageContract, cmdContract},
	{"version", usageVersion, cmdVersion},
}

// commandNames lists the subcommand names in help order.
func commandNames() []string {
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = c.name
	}
	return names
}

// commandNamed finds the subcommand called name.
func commandNamed(name string) (command, bool) {
	for _, c := range commands {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

// usageOf states how one command is called, empty for an unknown command.
func usageOf(name string) string {
	c, ok := commandNamed(name)
	if !ok {
		return ""
	}
	return c.usage
}

// printUsage writes the line that states one command's use, or every command's
// line when name is empty or unknown.
func printUsage(w io.Writer, name string) error {
	if line := usageOf(name); name != "" && line != "" {
		_, err := fmt.Fprintln(w, line)
		return err
	}
	if _, err := fmt.Fprintln(w, usageCommand); err != nil {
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

// report writes err, when there is one, to stderr and returns the failure
// status the process should exit with.
func report(err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// run maps args to a command and its result to the process exit status. It is
// the only owner of that status; no command exits the process itself.
func run(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, usageCommand)
		return 2
	}
	name, rest := args[0], args[1:]
	switch {
	case name == "--version" || name == "-version":
		fmt.Printf("evident-output %s\n", resolvedVersion())
		return 0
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
	err := c.run(rest)
	if errors.Is(err, errResultReported) {
		return 1
	}
	return report(err)
}

func main() { os.Exit(run(os.Args[1:])) }

func cmdVersion([]string) error {
	fmt.Printf("evident-output %s\n", resolvedVersion())
	return nil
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
	parent, name := os.DirFS(filepath.Dir(path)), filepath.Base(path)
	info, err := fs.Stat(parent, name)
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
		raw, err := fs.ReadFile(parent, name)
		if err != nil {
			return err
		}
		res = review.GoSource(name, string(raw))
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
	var buf bytes.Buffer
	res := evo.Execute(context.Background(), evo.Config{
		Name:    *subject,
		Output:  evo.Plain,
		Facades: evo.Facades{Stdout: &buf},
	}, func(ctx context.Context, r *evo.Run) error {
		it := r.Task(*item)
		switch *state {
		case "blocked":
			it.Define(func(context.Context) error { return evo.Refuse("blocked for preview") })
		case "failed":
			it.Define(func(context.Context) error { return evo.Fail("failed for preview") })
		default:
			it.Define(func(context.Context) error { return nil })
		}
		return nil
	})
	if res.Err != nil {
		return res.Err
	}
	profiles := preview.DefaultProfiles(buf.String())
	return writeJSON(os.Stdout, map[string]any{"profiles": profiles})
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
