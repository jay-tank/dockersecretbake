package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var composeFileCandidates = []string{
	"docker-compose.yml",
	"docker-compose.yaml",
	"compose.yml",
	"compose.yaml",
}

// resolveComposePath accepts either a direct path to a compose file, or a
// directory, in which case it looks for the standard compose filenames in
// order (compose.yaml is Compose V2's preferred name; docker-compose.yml is
// still overwhelmingly common in the wild, so both are tried).
func resolveComposePath(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return path, nil
	}
	for _, candidate := range composeFileCandidates {
		full := filepath.Join(path, candidate)
		if _, err := os.Stat(full); err == nil {
			return full, nil
		}
	}
	return "", fmt.Errorf("no compose file found in %s (looked for: %v)", path, composeFileCandidates)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: composehealthgap check <compose-file-or-dir> [--json] [--strict]")
		return 2
	}

	inputPath := args[1]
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

	path, err := resolveComposePath(inputPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	compose, err := ParseCompose(data)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := CheckCompose(compose)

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
