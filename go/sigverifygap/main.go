package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(stderr, "usage: sigverifygap check <dir> [--json] [--strict]")
		return 2
	}

	root := args[1]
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

	info, err := os.Stat(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !info.IsDir() {
		fmt.Fprintln(stderr, "sigverifygap: <dir> must be a directory")
		return 2
	}

	findings, err := ScanTree(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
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

// ScanTree walks root, applies the SV001 pipeline check to every GitHub
// Actions workflow and GitLab CI file, and the SV002 image-policy check to
// every Kubernetes/Helm-templated manifest found, and returns every
// resulting Finding sorted for deterministic output.
func ScanTree(root string) ([]Finding, error) {
	ignores, err := LoadIgnoreList(root)
	if err != nil {
		return nil, fmt.Errorf("reading .sigverifygapignore: %w", err)
	}

	var findings []Finding
	var imageRefs []ImageRef
	hasPolicy := false

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			relPath = path
		}
		relPath = filepath_ToSlash(relPath)

		switch {
		case IsGithubWorkflowPath(relPath), IsGitlabCIPath(relPath):
			content, err := readFile(path)
			if err != nil {
				return fmt.Errorf("reading %s: %w", path, err)
			}
			pipelineFindings, err := CheckPipelineFile(relPath, content, ignores)
			if err != nil {
				return err
			}
			findings = append(findings, pipelineFindings...)

		case IsK8sManifestCandidate(relPath):
			content, err := readFile(path)
			if err != nil {
				return fmt.Errorf("reading %s: %w", path, err)
			}
			refs, filePolicy := ScanK8sManifest(relPath, content)
			if filePolicy {
				hasPolicy = true
			}
			for _, r := range refs {
				if ImageLineIgnored(relPath, content, r.Image, ignores) {
					continue
				}
				imageRefs = append(imageRefs, r)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if !hasPolicy {
		for _, r := range imageRefs {
			findings = append(findings, Finding{
				Code:     "SV002",
				Severity: Warning,
				File:     r.File,
				Message: fmt.Sprintf(
					"%s %q references image %q with no Kyverno ClusterImagePolicy/ImageVerificationPolicy or Connaisseur ImagePolicy found anywhere in this directory tree — the image may be deployed with no admission-time signature check (this may be a false positive if such a policy lives in a separate cluster-config repo)",
					r.Kind, r.Name, r.Image,
				),
			})
		}
	}

	sortFindings(findings)
	return findings, nil
}

func sortFindings(findings []Finding) {
	// Simple, dependency-free stable sort by file, then line, then code.
	for i := 1; i < len(findings); i++ {
		for j := i; j > 0 && lessFinding(findings[j], findings[j-1]); j-- {
			findings[j], findings[j-1] = findings[j-1], findings[j]
		}
	}
}

func lessFinding(a, b Finding) bool {
	if a.File != b.File {
		return a.File < b.File
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Code < b.Code
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
