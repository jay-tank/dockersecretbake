package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: changelogdrift check <dir> [--json] [--strict]")
		return 2
	}

	if len(args) < 2 {
		fmt.Fprintln(stderr, "usage: changelogdrift check <dir> [--json] [--strict]")
		return 2
	}

	dir := args[1]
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

	info, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !info.IsDir() {
		fmt.Fprintf(stderr, "%s is not a directory\n", dir)
		return 2
	}

	manifests, err := FindManifests(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if len(manifests) == 0 {
		fmt.Fprintf(stderr, "no supported manifest (package.json, pyproject.toml, Cargo.toml) with a version field found in %s\n", dir)
		return 2
	}

	changelogPath := filepath.Join(dir, "CHANGELOG.md")
	changelogData, err := os.ReadFile(changelogPath)
	if err != nil {
		if os.IsNotExist(err) {
			// No CHANGELOG.md at all is not this tool's business to force:
			// a project may legitimately choose not to keep one.
			fmt.Fprintln(stdout, "No CHANGELOG.md found; nothing to check (this is not an error).")
			return 0
		}
		fmt.Fprintln(stderr, err)
		return 2
	}

	entries, hasUnreleased := ParseChangelog(string(changelogData))
	findings := CheckManifests(manifests, entries, hasUnreleased)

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
