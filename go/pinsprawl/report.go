package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// RenderText renders findings as human-readable lines.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "pinsprawl: no provider version drift found"
	}
	var buf bytes.Buffer
	blockers, warns := 0, 0
	for _, f := range findings {
		tag := "WARN "
		if f.Severity == Blocker {
			tag = "BLOCK"
			blockers++
		} else {
			warns++
		}
		fmt.Fprintf(&buf, "[%s] %s: %s\n", tag, f.Rule, f.Message)
	}
	fmt.Fprintf(&buf, "\n%d blocker(s), %d warning(s)\n", blockers, warns)
	return buf.String()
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
