package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "No commitment drift found."
	}

	var totalWaste float64
	for _, f := range findings {
		totalWaste += f.EstimatedWaste
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Found %d commitment drift finding(s), an estimated $%.2f/month exposed:\n\n", len(findings), round2(totalWaste))
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s][%s] (%s) %s\n", f.Code, strings.ToUpper(string(f.Severity)), f.CommitmentID, f.Message)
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
