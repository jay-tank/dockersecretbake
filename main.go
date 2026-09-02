package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "scan" {
		fmt.Fprintln(stderr, "usage: dockersecretbake scan <Dockerfile|directory> [--json] [--strict]")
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

	files, err := FindDockerfiles(target)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	var all []Instruction
	for _, f := range files {
		instructions, err := ParseFile(f)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		all = append(all, instructions...)
	}

	findings := Evaluate(all)

	if jsonOut {
		out, err := RenderJSON(findings)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprint(stdout, RenderText(findings))
	}

	hasBlocker := false
	hasWarning := false
	for _, f := range findings {
		switch f.Severity {
		case Blocker:
			hasBlocker = true
		case Warning:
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
