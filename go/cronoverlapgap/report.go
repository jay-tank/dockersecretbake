package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// sortFindings orders findings deterministically by namespace, then code,
// then object, so text and JSON output never depend on map/slice iteration
// order.
func sortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Namespace != b.Namespace {
			return a.Namespace < b.Namespace
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Object < b.Object
	})
}

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	sortFindings(findings)

	if len(findings) == 0 {
		return "No CronJob concurrency-overlap risks found."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Found %d CronJob concurrency-overlap risk(s):\n\n", len(findings))
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s] (%s) %s: %s\n", f.Code, f.Severity, f.Object, f.Message)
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
