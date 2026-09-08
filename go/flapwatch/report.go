package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// sortFindings orders findings deterministically by file, then group, then
// alert name, then code, so text and JSON output never depend on scan
// order or map/directory-walk iteration order.
func sortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Group != b.Group {
			return a.Group < b.Group
		}
		if a.AlertName != b.AlertName {
			return a.AlertName < b.AlertName
		}
		return a.Code < b.Code
	})
}

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	sortFindings(findings)

	if len(findings) == 0 {
		return "No missing-duration alerting rules found."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Found %d alerting rule duration finding(s):\n\n", len(findings))
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s] (%s) %s: alert %q in group %q: %s\n",
			f.Code, f.Severity, f.File, f.AlertName, f.Group, f.Message)
	}
	return b.String()
}

// RenderJSON formats findings as an indented JSON array for CI/tooling use.
func RenderJSON(findings []Finding) (string, error) {
	sortFindings(findings)

	if findings == nil {
		findings = []Finding{}
	}
	out, err := json.MarshalIndent(findings, "", "  ")
	if err != nil {
		return "", fmt.Errorf("rendering findings as JSON: %w", err)
	}
	return string(out), nil
}
