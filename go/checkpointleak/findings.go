package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Severity levels for a Finding.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// RuleID identifies which checkpointleak check produced a Finding.
type RuleID string

const (
	// CL001: a checkpoint/weight file is CURRENTLY tracked by git and is
	// NOT covered by any applicable Git LFS filter rule. This weight is
	// already bloating the repo's permanent history.
	CL001 RuleID = "CL001"
	// CL002: a checkpoint/weight file is untracked, not gitignored, and
	// not covered by an LFS filter — a near-miss, one `git add .` away
	// from CL001.
	CL002 RuleID = "CL002"
)

// Finding is one reported issue.
type Finding struct {
	Rule     RuleID   `json:"rule"`
	Severity Severity `json:"severity"`
	Path     string   `json:"path"`
	SizeHR   string   `json:"sizeHuman"`
	Message  string   `json:"message"`
}

func newCL001(relPath string, size int64) Finding {
	hr := humanSize(size)
	return Finding{
		Rule:     CL001,
		Severity: Blocker,
		Path:     relPath,
		SizeHR:   hr,
		Message: fmt.Sprintf(
			"%s (%s) is a git-tracked model checkpoint/weight file with no applicable Git LFS filter — it is already permanently bloating this repo's history. Remediate with `git lfs track %q` followed by `git lfs migrate import --include=%q` (rewrites history), or move the artifact to a model registry / Hugging Face Hub / DVC remote and reference it there instead",
			relPath, hr, "*"+extOf(relPath), relPath,
		),
	}
}

func newCL002(relPath string, size int64) Finding {
	hr := humanSize(size)
	return Finding{
		Rule:     CL002,
		Severity: Warning,
		Path:     relPath,
		SizeHR:   hr,
		Message: fmt.Sprintf(
			"%s (%s) is an untracked model checkpoint/weight file, not excluded by any applicable .gitignore, and not covered by Git LFS — one `git add .` away from permanently bloating this repo's history. Add a Git LFS rule first (`git lfs track %q`) or gitignore it before committing",
			relPath, hr, "*"+extOf(relPath),
		),
	}
}

func extOf(relPath string) string {
	idx := strings.LastIndex(relPath, ".")
	if idx < 0 {
		return relPath
	}
	return relPath[idx:]
}

// humanSize renders bytes as a human-readable size (KB/MB/GB), matching
// common binary-prefix conventions used by tools like `du -h`.
func humanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%dB", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	units := "KMGTPE"
	return fmt.Sprintf("%.1f%cB", float64(bytes)/float64(div), units[exp])
}

// RenderText renders findings as human-readable text.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "checkpointleak: no issues found"
	}
	sorted := sortedFindings(findings)
	var b strings.Builder
	for _, f := range sorted {
		fmt.Fprintf(&b, "[%s] %s: %s\n", f.Rule, strings.ToUpper(string(f.Severity)), f.Message)
	}
	fmt.Fprintf(&b, "\n%d finding(s)", len(sorted))
	return strings.TrimRight(b.String(), "\n")
}

// RenderJSON renders findings as JSON.
func RenderJSON(findings []Finding) (string, error) {
	sorted := sortedFindings(findings)
	if sorted == nil {
		sorted = []Finding{}
	}
	out, err := json.MarshalIndent(sorted, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func sortedFindings(findings []Finding) []Finding {
	sorted := make([]Finding, len(findings))
	copy(sorted, findings)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Path != sorted[j].Path {
			return sorted[i].Path < sorted[j].Path
		}
		return sorted[i].Rule < sorted[j].Rule
	})
	return sorted
}
