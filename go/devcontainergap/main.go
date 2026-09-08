package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// devContainerCandidates are the paths tried, in order, when the CLI is
// pointed at a directory rather than a devcontainer.json file directly.
var devContainerCandidates = []string{
	filepath.Join(".devcontainer", "devcontainer.json"),
	"devcontainer.json",
}

// resolveDevContainerPath accepts either a direct path to a
// devcontainer.json file, or a repo/project directory, in which case it
// looks for ".devcontainer/devcontainer.json" (the standard layout) and
// falls back to "devcontainer.json" at the root (a supported, if less
// common, single-file layout).
func resolveDevContainerPath(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return path, nil
	}
	for _, candidate := range devContainerCandidates {
		full := filepath.Join(path, candidate)
		if _, err := os.Stat(full); err == nil {
			return full, nil
		}
	}
	return "", fmt.Errorf("no devcontainer.json found in %s (looked for: %v)", path, devContainerCandidates)
}

// buildCheckOptions resolves and loads the Dockerfile and any
// docker-compose files a devcontainer.json references, tolerating either
// being absent or unreadable (v0.1 treats an unresolvable reference as "not
// enough information," not an error — see DETAILS.md).
func buildCheckOptions(devContainerPath string, raw []byte, dc *DevContainer) CheckOptions {
	opts := CheckOptions{
		DevContainerPath: devContainerPath,
		RawJSON:          raw,
		ComposeFiles:     map[string][]byte{},
	}

	dir := filepath.Dir(devContainerPath)

	dockerfileRel := dc.DockerFile
	if dc.Build != nil && dc.Build.Dockerfile != "" {
		dockerfileRel = dc.Build.Dockerfile
	}
	if dockerfileRel != "" {
		var context string
		if dc.Build != nil {
			context = dc.Build.Context
		}
		base := dir
		if context != "" {
			base = filepath.Join(dir, context)
		}
		if data, err := os.ReadFile(filepath.Join(base, dockerfileRel)); err == nil {
			opts.DockerfileData = data
		} else if data, err := os.ReadFile(filepath.Join(dir, dockerfileRel)); err == nil {
			// Fall back to resolving relative to the devcontainer.json
			// directory itself, in case "context" wasn't set the way we
			// assumed.
			opts.DockerfileData = data
		}
	}

	for _, rel := range dockerComposeFiles(dc.DockerComposeFile) {
		full := filepath.Join(dir, rel)
		if data, err := os.ReadFile(full); err == nil {
			opts.ComposeFiles[full] = data
		}
	}

	return opts
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: devcontainergap check <devcontainer.json-or-dir> [--json] [--strict]")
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

	path, err := resolveDevContainerPath(inputPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	dc, err := ParseDevContainer(raw)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	opts := buildCheckOptions(path, raw, dc)

	repoIgnores, err := loadRepoIgnores(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	findings := CheckDevContainer(dc, opts)

	var kept []Finding
	for _, f := range findings {
		if repoIgnores[f.Code] {
			continue
		}
		kept = append(kept, f)
	}
	findings = kept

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
