package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: otelspangap check <file-or-dir> [--json] [--strict]")
		return 2
	}

	path := args[1]
	jsonOut := false
	strict := false
	for _, a := range args[2:] {
		switch a {
		case "--json":
			jsonOut = true
		case "--strict":
			strict = true
		}
	}

	files, err := CollectFiles(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	ignores, err := LoadIgnoreFile(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	var findings []Finding
	for _, sf := range files {
		var (
			fFindings []Finding
			err       error
		)
		switch sf.Lang {
		case LangGo:
			fFindings, err = CheckGoFile(sf.Path, ignores)
		case LangPython:
			fFindings, err = CheckPythonFile(sf.Path, ignores)
		case LangNode:
			fFindings, err = CheckNodeFile(sf.Path, ignores)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		findings = append(findings, fFindings...)
	}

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
