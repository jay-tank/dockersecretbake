package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: pinsprawl check <repo-dir> [--json]")
		return 2
	}

	path := args[1]
	jsonOut := false
	for _, a := range args[2:] {
		if a == "--json" {
			jsonOut = true
		}
	}

	info, err := os.Stat(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !info.IsDir() {
		fmt.Fprintln(stderr, "pinsprawl: <repo-dir> must be a directory")
		return 2
	}

	res, err := ScanDir(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := Check(res)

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
