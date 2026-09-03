package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "scan" {
		fmt.Fprintln(stderr, "usage: logsamplinggap scan <source-dir> [--json] [--strict]")
		return 2
	}

	srcDir := args[1]
	jsonOut := false
	strict := false
	for _, a := range args[2:] {
		switch a {
		case "--json":
			jsonOut = true
		case "--strict":
			strict = true
		default:
			fmt.Fprintf(stderr, "unknown flag: %s\n", a)
			return 2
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

	files, err := ScanDir(srcDir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if len(files) == 0 {
		fmt.Fprintf(stderr, "no .go/.py/.yaml/.yml source files found under %s\n", srcDir)
		return 2
	}

	findings := CheckAll(files)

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

	hasBlocker := false
	hasWarning := false
	for _, f := range findings {
		if f.Severity == Blocker {
			hasBlocker = true
		} else {
			hasWarning = true
		}
	}
	if hasBlocker {
		return 1
	}
	if strict && hasWarning {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
