package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "No catalog-info.yaml issues found."
	}

	var b strings.Builder
	blockers, warns := 0, 0
	for _, f := range findings {
		if f.Severity == Blocker {
			blockers++
		} else {
			warns++
		}
	}
	fmt.Fprintf(&b, "Found %d issue(s): %d blocker(s), %d warning(s)\n\n", len(findings), blockers, warns)
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s] (%s) %s: %s\n", f.Code, f.Severity, f.Path, f.Message)
	}
	return b.String()
}

// RenderJSON formats findings as an indented JSON array for CI/tooling use.
func RenderJSON(findings []Finding) (string, error) {
	if findings == nil {
		findings = []Finding{}
	}
	out, err := json.MarshalIndent(findings, "", "  ")
	if err != nil {
		return "", fmt.Errorf("rendering findings as JSON: %w", err)
	}
	return string(out), nil
}
