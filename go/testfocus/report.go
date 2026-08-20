package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderText renders a ranked worklist as a human-readable table, limited
// to the top n entries (n <= 0 means no limit).
func RenderText(ranked []RankedFile, top int) string {
	if top > 0 && top < len(ranked) {
		ranked = ranked[:top]
	}
	if len(ranked) == 0 {
		return "No files to rank."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%-6s %-10s %-8s  %s\n", "SCORE", "COVERAGE", "CHURN", "FILE")
	for _, r := range ranked {
		fmt.Fprintf(&b, "%-6.1f %-10s %-8d  %s\n",
			r.Score, fmt.Sprintf("%.1f%%", r.Coverage), r.Churn, r.File)
	}
	return strings.TrimRight(b.String(), "\n")
}

// RenderJSON renders a ranked worklist as a JSON array, limited to the top
// n entries (n <= 0 means no limit).
func RenderJSON(ranked []RankedFile, top int) (string, error) {
	if top > 0 && top < len(ranked) {
		ranked = ranked[:top]
	}
	out, err := json.MarshalIndent(ranked, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}
