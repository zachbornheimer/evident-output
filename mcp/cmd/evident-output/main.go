// Command evident-output provides review/preview/explain CLI parity with MCP tools.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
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

// usageCommand lists the commands; usageOf states how each one is called.
const usageCommand = "usage: evident-output <adopt|review|preview|explain|contract|version> [args…]"

const (
	usageAdopt    = "usage: evident-output adopt [--cursor=PATH] [--limit=N] <dir>"
	usageReview   = "usage: evident-output review <file.go|dir>"
	usagePreview  = "usage: evident-output preview [--subject=NAME] [--item=NAME] [--state=ok|blocked|failed]"
	usageExplain  = "usage: evident-output explain [RULE_ID]"
	usageContract = "usage: evident-output contract [--dir PATH]"
)

// usageOf states how one command is called, empty for an unknown command.
func usageOf(name string) string {
	switch name {
	case "adopt":
		return usageAdopt
	case "review":
		return usageReview
	case "preview":
		return usagePreview
	case "explain":
		return usageExplain
	case "contract":
		return usageContract
	case "version":
		return "usage: evident-output version"
	}
	return ""
}

// printUsage writes every command with the line that states its use.
func printUsage() {
	fmt.Fprintln(os.Stdout, usageCommand)
	for _, name := range []string{"adopt", "review", "preview", "explain", "contract", "version"} {
		fmt.Fprintln(os.Stdout, usageOf(name))
	}
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, usageCommand)
		os.Exit(2)
	}
	name, rest := args[0], args[1:]
	switch {
	case name == "--version" || name == "-version":
		fmt.Printf("evident-output %s\n", resolvedVersion())
		return
	case name == "help" || name == "-h" || name == "--help":
		printUsage()
		return
	case len(rest) > 0 && (rest[0] == "-h" || rest[0] == "--help"):
		if line := usageOf(name); line != "" {
			fmt.Fprintln(os.Stdout, line)
			return
		}
		fmt.Fprintln(os.Stderr, usageCommand)
		os.Exit(2)
	}
	var err error
	switch name {
	case "version":
		fmt.Printf("evident-output %s\n", resolvedVersion())
	case "adopt":
		err = cmdAdopt(rest)
	case "review":
		err = cmdReview(rest)
	case "preview":
		err = cmdPreview(rest)
	case "explain":
		err = cmdExplain(rest)
	case "contract":
		err = cmdContract(rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", name)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func cmdAdopt(args []string) error {
	opts := adopt.InventoryOptions{}
	dir := ""
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--cursor="):
			opts.Cursor = strings.TrimPrefix(a, "--cursor=")
		case strings.HasPrefix(a, "--limit="):
			n, err := strconv.Atoi(strings.TrimPrefix(a, "--limit="))
			if err != nil {
				return errors.New(usageAdopt)
			}
			opts.Limit = n
		default:
			dir = a
		}
	}
	if dir == "" {
		return errors.New(usageAdopt)
	}
	page, err := adopt.InventoryPage(dir, opts)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(page)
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
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res); err != nil {
		return err
	}
	if res.RecheckRequired {
		os.Exit(1)
	}
	return nil
}

func cmdPreview(args []string) error {
	subject, item, state := "demo", "status", "ok"
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--subject="):
			subject = strings.TrimPrefix(a, "--subject=")
		case strings.HasPrefix(a, "--item="):
			item = strings.TrimPrefix(a, "--item=")
		case strings.HasPrefix(a, "--state="):
			state = strings.TrimPrefix(a, "--state=")
		}
	}
	var buf bytes.Buffer
	_ = evo.Execute(context.Background(), evo.Config{
		Name:    subject,
		Output:  evo.Plain,
		Facades: evo.Facades{Stdout: &buf},
	}, func(ctx context.Context, r *evo.Run) error {
		it := r.Task(item)
		switch state {
		case "blocked":
			it.Define(func(context.Context) error { return evo.Refuse("blocked for preview") })
		case "failed":
			it.Define(func(context.Context) error { return evo.Fail("failed for preview") })
		default:
			it.Define(func(context.Context) error { return nil })
		}
		return nil
	})
	profiles := preview.DefaultProfiles(buf.String())
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{"profiles": profiles})
}

func cmdExplain(args []string) error {
	if len(args) < 1 {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"guides": catalog.All()})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if r, ok := rules.Explain(args[0]); ok {
		return enc.Encode(r)
	}
	if r, ok := rules.RetiredRuleByID(args[0]); ok {
		return enc.Encode(map[string]any{"retired": r})
	}
	return fmt.Errorf("unknown rule %q", args[0])
}
