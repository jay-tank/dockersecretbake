package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// FindWorkflowFiles resolves a path to a sorted list of GitHub Actions
// workflow files (`.github/workflows/*.yml`/`.yaml`) to scan for inline
// `docker build --build-arg` invocations. If path is a single file, it is
// returned as-is (trusting an explicit path); if it's a directory, its
// `.github/workflows` subdirectory (if present) is scanned.
func FindWorkflowFiles(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{path}, nil
	}

	workflowsDir := path + "/.github/workflows"
	entries, err := os.ReadDir(workflowsDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var found []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml") {
			found = append(found, workflowsDir+"/"+name)
		}
	}
	return found, nil
}

// buildArgPattern matches `--build-arg NAME=value` or `--build-arg=NAME=value`
// (space or `=` separator before the flag value), capturing NAME and value.
var buildArgPattern = regexp.MustCompile(`--build-arg[= ]([A-Za-z_][A-Za-z0-9_]*)=(\S+)`)

// ScanWorkflowFile reads a GitHub Actions workflow file and flags any
// `docker build ... --build-arg <SECRET_NAME>=<value>` step — the same
// underlying bug (a secret-shaped value flowing into a build stage's ARG,
// which then bakes into that stage's layer history if the Dockerfile uses
// it in a RUN) reached through the CI invocation instead of the Dockerfile
// itself.
func ScanWorkflowFile(path string) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var findings []Finding
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if !strings.Contains(line, "--build-arg") {
			continue
		}
		for _, m := range buildArgPattern.FindAllStringSubmatch(line, -1) {
			name, value := m[1], m[2]
			if !looksSecretKey(name) {
				continue
			}
			if !looksLikeRealValue(value) && !strings.Contains(value, "secrets.") {
				continue
			}
			findings = append(findings, Finding{
				Code:     "LL004",
				Severity: Warning,
				Key:      name,
				File:     path,
				Line:     lineNum,
				Message: fmt.Sprintf(
					"docker build passes --build-arg %s here — verify the Dockerfile only consumes this "+
						"ARG via `RUN --mount=type=secret`, never inside a plain RUN command, or its value "+
						"bakes permanently into the built stage's layer history regardless of this workflow "+
						"masking the value in its own logs.",
					name,
				),
			})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return findings, nil
}
