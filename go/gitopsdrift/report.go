package main

import (
	"encoding/json"
	"fmt"
	"io"
)

// WriteText renders findings as human-readable text to w.
func WriteText(w io.Writer, findings []Finding) {
	if len(findings) == 0 {
		fmt.Fprintln(w, "gitopsdrift: no drift detected")
		return
	}
	for _, f := range findings {
		loc := f.Kind + "/" + f.Name
		if f.Namespace != "" {
			loc = f.Kind + "/" + f.Namespace + "/" + f.Name
		}
		fmt.Fprintf(w, "[%s] %s %s: %s\n", f.Rule, f.Severity, loc, f.Message)
		for _, c := range f.Changes {
			fmt.Fprintf(w, "    %s: desired=%v live=%v\n", c.Path, c.Desired, c.Live)
		}
	}
	fmt.Fprintf(w, "\n%d finding(s)\n", len(findings))
}

// jsonFinding mirrors Finding with stable, lowercase JSON keys.
type jsonFinding struct {
	Rule      string        `json:"rule"`
	Severity  Severity      `json:"severity"`
	Key       string        `json:"key"`
	Kind      string        `json:"kind"`
	Namespace string        `json:"namespace,omitempty"`
	Name      string        `json:"name"`
	Source    string        `json:"source,omitempty"`
	Message   string        `json:"message"`
	Changes   []FieldChange `json:"changes,omitempty"`
}

// WriteJSON renders findings as JSON to w.
func WriteJSON(w io.Writer, findings []Finding) error {
	out := make([]jsonFinding, 0, len(findings))
	for _, f := range findings {
		out = append(out, jsonFinding{
			Rule: f.Rule, Severity: f.Severity, Key: f.Key, Kind: f.Kind,
			Namespace: f.Namespace, Name: f.Name, Source: f.Source,
			Message: f.Message, Changes: f.Changes,
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// HasBlocking reports whether any finding should cause a non-zero exit:
// blocker severity always; info/warn only when strict is set for orphans,
// but missing-resource (warn) always counts as actionable drift too.
func HasBlocking(findings []Finding, strict bool) bool {
	for _, f := range findings {
		switch f.Severity {
		case SeverityBlocker:
			return true
		case SeverityWarn:
			return true
		case SeverityInfo:
			if strict {
				return true
			}
		}
	}
	return false
}
