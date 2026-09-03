package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderText renders findings as a human-readable report.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "envvartypogap: no near-miss env var name pairs found."
	}

	var b strings.Builder
	for i, f := range findings {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "[%s] %s (%s)\n", f.Code, f.Message, f.Severity)
		fmt.Fprintf(&b, "  %q vs %q — edit distance %d\n", f.NameA, f.NameB, f.Distance)
		fmt.Fprintf(&b, "  %s (%d occurrence(s)):\n", f.NameA, len(f.OccursA))
		for _, o := range f.OccursA {
			fmt.Fprintf(&b, "    %s:%d\n", o.File, o.Line)
		}
		fmt.Fprintf(&b, "  %s (%d occurrence(s)):\n", f.NameB, len(f.OccursB))
		for _, o := range f.OccursB {
			fmt.Fprintf(&b, "    %s:%d\n", o.File, o.Line)
		}
	}

	blockers, warnings := 0, 0
	for _, f := range findings {
		if f.Severity == SeverityBlocker {
			blockers++
		} else {
			warnings++
		}
	}
	fmt.Fprintf(&b, "\n%d blocker(s) (EV001), %d warning(s) (EV002)\n", blockers, warnings)

	return b.String()
}

// RenderJSON renders findings as JSON.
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
