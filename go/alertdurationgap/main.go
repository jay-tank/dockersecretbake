package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: alertdurationgap check <rules-file.yml|rules-dir> [--json] [--strict]")
		return 2
	}

	target := args[1]
	jsonOut := false
	strict := false
	for _, a := range args[2:] {
		switch a {
		case "--json":
			jsonOut = true
		case "--strict":
			strict = true
		default:
			fmt.Fprintf(stderr, "unknown flag %q\n", a)
			return 2
		}
	}

	files, err := LoadRuleFiles(target)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := CheckRules(files)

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

	hasWarning := false
	for _, f := range findings {
		if f.Severity == Blocker {
			return 1
		}
		if f.Severity == Warning {
			hasWarning = true
		}
	}
	if strict && hasWarning {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
