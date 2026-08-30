package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// sortFindings orders findings deterministically by service, then code, then
// depends_on target, so text and JSON output never depend on map iteration
// order.
func sortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Service != b.Service {
			return a.Service < b.Service
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.DependsOn < b.DependsOn
	})
}

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	sortFindings(findings)

	if len(findings) == 0 {
		return "No depends_on/healthcheck gaps found."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Found %d depends_on/healthcheck gap(s):\n\n", len(findings))
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s] (%s) %s -> %s: %s\n", f.Code, f.Severity, f.Service, f.DependsOn, f.Message)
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
