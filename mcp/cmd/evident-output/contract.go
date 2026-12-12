package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"

	"github.com/zachbornheimer/evident-output/mcp/v2/internal/apisurface"
	evo "github.com/zachbornheimer/evident-output/v2"
)

func cmdContract(_ context.Context, _ *evo.Run, args []string) error {
	dir, err := parseContractDir(args)
	if err != nil {
		return err
	}
	rep, err := apisurface.CheckDir(dir)
	if err != nil {
		return err
	}
	if rep.OK() {
		return nil
	}
	return rep
}

// parseContractDir reads the directory to check from args, defaulting to the
// working directory.
func parseContractDir(args []string) (string, error) {
	flags := flag.NewFlagSet("contract", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("dir", "", "directory holding the API surface fixtures")
	if err := flags.Parse(args); err != nil {
		return "", errors.New(usageContract)
	}
	if flags.NArg() != 0 {
		return "", errors.New(usageContract)
	}
	if *dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		return cwd, nil
	}
	return *dir, nil
}
