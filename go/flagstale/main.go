package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 3 || args[0] != "scan" {
		fmt.Fprintln(stderr, "usage: flagstale scan <source-dir> <flag-state.json|yaml> [--json]")
		return 2
	}

	srcDir := args[1]
	statePath := args[2]
	jsonOut := false
	for _, a := range args[3:] {
		if a == "--json" {
			jsonOut = true
		}
	}

	info, err := os.Stat(srcDir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !info.IsDir() {
		fmt.Fprintf(stderr, "%s is not a directory\n", srcDir)
		return 2
	}

	stateData, err := os.ReadFile(statePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	state, err := ParseFlagState(stateData)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	checks, err := ScanDir(srcDir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := CheckFlags(checks, state)

	if jsonOut {
		out, err := RenderJSON(findings)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprintln(stdout, RenderText(findings))
	}

	for _, f := range findings {
		if f.Severity == Blocker {
			return 1
		}
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
