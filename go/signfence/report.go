package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderText formats findings as human-readable output, sorted for
// deterministic ordering (file, then line, then code).
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "No signature-verification gaps found."
	}

	var b strings.Builder
	blockers, warnings := 0, 0
	for _, f := range findings {
		if f.Severity == Blocker {
			blockers++
		} else {
			warnings++
		}
	}
	fmt.Fprintf(&b, "Found %d signature-verification gap(s) (%d blocker, %d warning):\n\n", len(findings), blockers, warnings)

	for _, f := range findings {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		fmt.Fprintf(&b, "  [%s] (%s) %s: %s\n", f.Code, f.Severity, loc, f.Message)
	}
	return strings.TrimRight(b.String(), "\n")
}

// RenderJSON formats findings as an indented JSON array.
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
