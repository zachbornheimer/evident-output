package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/zachbornheimer/evident-output/mcp/v2/internal/buildversion"
)

const installedVersionUnset = buildversion.Unset

var Version = installedVersionUnset

func main() {
	args := os.Args[1:]
	if len(args) > 0 && isVersionQuery(args[0]) {
		fmt.Printf("evident-output-mcp %s\n", resolvedVersion())
		os.Exit(0)
	}
	if code := dispatchCLI(args); code >= 0 {
		os.Exit(code)
	}
	if cwd, err := os.Getwd(); err == nil {
		maybeAutoUpdate(cwd, os.Args, osEnv{}, osFiles{}, execRunner{}, syscallExecer{}, liveIdentity())
	}
	fmt.Fprintf(os.Stderr, "evident-output-mcp %s starting (stdio)\n", resolvedVersion())
	runStdioServer(os.Stdin, os.Stdout)
}

func isVersionQuery(arg string) bool {
	return arg == "--version" || arg == "version"
}

func dispatchCLI(args []string) int {
	if len(args) == 0 {
		return -1
	}
	if code := runConfig(args); code >= 0 {
		return code
	}
	return runUpdate(args)
}

func resolvedVersion() string {
	return buildversion.Resolve(Version, buildversion.PublishedRelease, debug.ReadBuildInfo)
}
