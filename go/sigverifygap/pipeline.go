package main

import (
	"fmt"
	"os"
	"strings"
)

// IsGithubWorkflowPath reports whether relPath looks like a GitHub Actions
// workflow file: anything under a .github/workflows/ directory ending in
// .yml or .yaml.
func IsGithubWorkflowPath(relPath string) bool {
	norm := filepath_ToSlash(relPath)
	if !strings.Contains(norm, ".github/workflows/") {
		return false
	}
	return hasYAMLExt(norm)
}

// IsGitlabCIPath reports whether relPath is a GitLab CI pipeline file: a
// file literally named .gitlab-ci.yml (GitLab does not support any other
// filename for the root pipeline definition without extra config, so this
// tool only recognizes that exact name — the common, default case).
func IsGitlabCIPath(relPath string) bool {
	norm := filepath_ToSlash(relPath)
	base := norm
	if idx := strings.LastIndex(norm, "/"); idx != -1 {
		base = norm[idx+1:]
	}
	return base == ".gitlab-ci.yml"
}

func hasYAMLExt(p string) bool {
	return strings.HasSuffix(p, ".yml") || strings.HasSuffix(p, ".yaml")
}

// filepath_ToSlash normalizes path separators to "/" for matching, without
// pulling in the full path/filepath API surface for this one need.
func filepath_ToSlash(p string) string {
	return strings.ReplaceAll(p, "\\", "/")
}

// CheckPipelineFile runs the SV001 check against a single GitHub Actions
// workflow or GitLab CI file: it is a whole-file gate, per the v0.1 spec —
// if the file contains any non-ignored line invoking a trigger keyword
// (docker push/run, kubectl apply, helm install/upgrade) and NO line
// anywhere in the file invokes "cosign verify" (or verify-attestation, which
// contains the same "cosign verify" prefix... actually checked separately
// below), every matched trigger line is flagged SV001.
func CheckPipelineFile(relPath string, content []byte, ignores *IgnoreList) ([]Finding, error) {
	text := string(content)
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}

	lines := strings.Split(text, "\n")

	hasCosignVerify := false
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "cosign verify") {
			hasCosignVerify = true
			break
		}
	}

	if hasCosignVerify {
		return nil, nil
	}

	var findings []Finding
	for i, line := range lines {
		lower := strings.ToLower(line)
		for _, kw := range triggerKeywords {
			if !strings.Contains(lower, kw) {
				continue
			}
			if lineIgnored(ignores, relPath, line) {
				continue
			}
			findings = append(findings, Finding{
				Code:     "SV001",
				Severity: Blocker,
				File:     relPath,
				Line:     i + 1,
				Message: fmt.Sprintf(
					"step invokes %q with no `cosign verify`/`cosign verify-attestation` step anywhere in this pipeline file — the image is pushed/run/deployed with no cryptographic signature check before use",
					kw,
				),
			})
			break // one finding per line is enough even if multiple keywords match
		}
	}
	return findings, nil
}

// readFile is a small wrapper kept for testability/consistency with the
// rest of the package's file-reading calls.
func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
