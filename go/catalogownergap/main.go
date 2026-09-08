package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: catalogownergap check <path> [--json] [--strict]")
		return 2
	}

	path := "."
	jsonOut := false
	strict := false
	rest := args[1:]
	positional := false
	for _, a := range rest {
		switch a {
		case "--json":
			jsonOut = true
		case "--strict":
			strict = true
		default:
			path = a
			positional = true
		}
	}
	_ = positional

	result, err := ScanRepo(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	if jsonOut {
		out, err := RenderJSON(result.Findings)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprintln(stdout, RenderText(result.Findings))
	}

	hasBlocker := false
	hasWarn := false
	for _, f := range result.Findings {
		if f.Severity == Blocker {
			hasBlocker = true
		} else {
			hasWarn = true
		}
	}
	if hasBlocker {
		return 1
	}
	if strict && hasWarn {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
