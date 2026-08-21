package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Finding is a single tfplanstale check result.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

const (
	SeverityBlocker = "blocker"
	SeverityOK      = "ok"
)

// RuleTFSourceMismatch (TP001) fires when the current .tf source hash does
// not match the hash recorded at plan-generation time.
const RuleTFSourceMismatch = "TP001"

// RenderText renders findings as a human-readable report.
func RenderText(findings []Finding, recordedHash, currentHash string) string {
	var b strings.Builder
	if len(findings) == 0 {
		fmt.Fprintf(&b, "OK: current .tf source matches the source recorded at plan-generation time.\n")
		fmt.Fprintf(&b, "  hash: %s\n", currentHash)
		return strings.TrimRight(b.String(), "\n")
	}
	for _, f := range findings {
		fmt.Fprintf(&b, "[%s] %s: %s\n", strings.ToUpper(f.Severity), f.Rule, f.Message)
	}
	fmt.Fprintf(&b, "  recorded hash: %s\n", recordedHash)
	fmt.Fprintf(&b, "  current hash:  %s\n", currentHash)
	return strings.TrimRight(b.String(), "\n")
}

// jsonReport is the top-level shape of --json output.
type jsonReport struct {
	Stale         bool      `json:"stale"`
	Findings      []Finding `json:"findings"`
	RecordedHash  string    `json:"recorded_tf_source_hash"`
	CurrentHash   string    `json:"current_tf_source_hash"`
	PlanConfigMD  string    `json:"plan_config_hash,omitempty"`
}

// RenderJSON renders findings as a machine-readable JSON report.
func RenderJSON(findings []Finding, recordedHash, currentHash, planConfigHash string) (string, error) {
	report := jsonReport{
		Stale:        len(findings) > 0,
		Findings:     findings,
		RecordedHash: recordedHash,
		CurrentHash:  currentHash,
		PlanConfigMD: planConfigHash,
	}
	if report.Findings == nil {
		report.Findings = []Finding{}
	}
	out, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}
