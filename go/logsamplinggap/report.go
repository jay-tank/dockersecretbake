package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// RenderText renders findings as a human-readable report.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "logsamplinggap: no log-sampling gaps found."
	}

	sorted := make([]Finding, len(findings))
	copy(sorted, findings)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].File != sorted[j].File {
			return sorted[i].File < sorted[j].File
		}
		return sorted[i].Line < sorted[j].Line
	})

	var b strings.Builder
	blockers, warnings := 0, 0
	for _, f := range sorted {
		tag := "WARNING"
		if f.Severity == Blocker {
			tag = "BLOCKER"
			blockers++
		} else {
			warnings++
		}
		fmt.Fprintf(&b, "[%s] %s %s:%d\n  %s\n\n", tag, f.Rule, f.File, f.Line, f.Message)
	}
	fmt.Fprintf(&b, "%d finding(s): %d blocker(s), %d warning(s)\n", len(sorted), blockers, warnings)
	return strings.TrimRight(b.String(), "\n")
}

// RenderJSON renders findings as a JSON array.
func RenderJSON(findings []Finding) (string, error) {
	if findings == nil {
		findings = []Finding{}
	}
	out, err := json.MarshalIndent(findings, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}
