package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "scan" {
		fmt.Fprintln(stderr, "usage: layerleakgap scan <Dockerfile|directory> [--json] [--strict]")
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

	info, err := os.Stat(target)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	var allFindings []Finding

	// Dockerfile findings (LL001/LL002/LL003).
	dockerfiles, err := FindDockerfiles(target)
	if err != nil && info.IsDir() {
		// A directory with no Dockerfile is only fatal if it also has no
		// workflow files to check; decided below once we know both.
		dockerfiles = nil
	} else if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	dockerfileDirIgnore := target
	if !info.IsDir() {
		dockerfileDirIgnore = filepath.Dir(target)
	}
	ignores, err := LoadIgnoreFile(dockerfileDirIgnore)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	for _, path := range dockerfiles {
		instructions, err := ParseFile(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		inlineIgnored, err := LinesWithInlineIgnore(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		for _, f := range Evaluate(instructions) {
			if inlineIgnored[f.Line] || ignores.Suppresses(f) {
				continue
			}
			allFindings = append(allFindings, f)
		}
	}

	// GitHub Actions workflow findings (LL004).
	workflows, err := FindWorkflowFiles(target)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	for _, path := range workflows {
		findings, err := ScanWorkflowFile(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		for _, f := range findings {
			if ignores.Suppresses(f) {
				continue
			}
			allFindings = append(allFindings, f)
		}
	}

	if len(dockerfiles) == 0 && len(workflows) == 0 {
		fmt.Fprintf(stderr, "no Dockerfile or GitHub Actions workflow found in %s\n", target)
		return 2
	}

	if jsonOut {
		out, err := RenderJSON(allFindings)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	} else {
		fmt.Fprint(stdout, RenderText(allFindings))
	}

	hasBlocker := false
	hasWarning := false
	for _, f := range allFindings {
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
