package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Severity levels for a Finding.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// RuleID identifies which shellhistleak check produced a Finding.
type RuleID string

const (
	// SH001: a high-confidence secret-shaped pattern (Authorization
	// header, connection-string URL, git-clone-with-embedded-token).
	SH001 RuleID = "SH001"
	// SH002: a lower-confidence secret-shaped pattern (bare VAR=value
	// secret-named export/assignment, -p/--password flag).
	SH002 RuleID = "SH002"
)

// detectorLabels gives each DetectorID a short human-readable name used in
// finding messages.
var detectorLabels = map[DetectorID]string{
	DetAuthHeader:   "Authorization/API-key header",
	DetConnString:   "connection-string URL with embedded credentials",
	DetGitCredURL:   "git URL with embedded credentials",
	DetSecretExport: "secret-named variable assignment",
	DetPasswordFlag: "-p/--password flag with literal value",
}

// ruleForDetector maps each detector to the finding severity/rule it
// produces.
func ruleForDetector(id DetectorID) RuleID {
	switch id {
	case DetAuthHeader, DetConnString, DetGitCredURL:
		return SH001
	default:
		return SH002
	}
}

// Finding is one reported issue: a single detection on a single history
// line. The Secret field is NEVER the raw value — it is always the output
// of Redact(), so nothing here can leak a full credential even if a caller
// mishandles the struct.
type Finding struct {
	Rule       RuleID     `json:"rule"`
	Severity   Severity   `json:"severity"`
	Detector   DetectorID `json:"detector"`
	SourceFile string     `json:"sourceFile"`
	Line       int        `json:"line"`
	Format     string     `json:"format"`
	Message    string     `json:"message"`
	Redacted   string     `json:"redactedSecret"`
}

func newFinding(sourceFile string, format HistoryFormat, hl HistoryLine, d Detection) Finding {
	rule := ruleForDetector(d.ID)
	sev := Blocker
	if rule == SH002 {
		sev = Warning
	}
	redacted := Redact(d.Secret)
	label := detectorLabels[d.ID]
	return Finding{
		Rule:       rule,
		Severity:   sev,
		Detector:   d.ID,
		SourceFile: sourceFile,
		Line:       hl.Line,
		Format:     string(format),
		Message:    fmt.Sprintf("%s:%d: %s (redacted: %s)", sourceFile, hl.Line, label, redacted),
		Redacted:   redacted,
	}
}

// RenderText renders findings as human-readable text.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "shellhistleak: no issues found"
	}
	sorted := sortedFindings(findings)
	var b strings.Builder
	for _, f := range sorted {
		fmt.Fprintf(&b, "[%s] %s: %s\n", f.Rule, strings.ToUpper(string(f.Severity)), f.Message)
	}
	fmt.Fprintf(&b, "\n%d finding(s)", len(sorted))
	return strings.TrimRight(b.String(), "\n")
}

// RenderJSON renders findings as JSON. The secret redaction already
// happened when the Finding was built, so this is a plain marshal.
func RenderJSON(findings []Finding) (string, error) {
	sorted := sortedFindings(findings)
	if sorted == nil {
		sorted = []Finding{}
	}
	out, err := json.MarshalIndent(sorted, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func sortedFindings(findings []Finding) []Finding {
	sorted := make([]Finding, len(findings))
	copy(sorted, findings)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].SourceFile != sorted[j].SourceFile {
			return sorted[i].SourceFile < sorted[j].SourceFile
		}
		if sorted[i].Line != sorted[j].Line {
			return sorted[i].Line < sorted[j].Line
		}
		return sorted[i].Rule < sorted[j].Rule
	})
	return sorted
}
