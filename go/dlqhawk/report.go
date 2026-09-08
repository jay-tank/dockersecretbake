package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "No missing dead-letter-queue configuration found.\n"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Found %d finding(s):\n\n", len(findings))
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s] (%s) %s:%d: %s %q\n      %s\n\n", f.Code, f.Severity, f.File, f.Line, f.Kind, f.Name, f.Message)
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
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
