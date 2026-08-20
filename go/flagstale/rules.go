package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one flag-staleness issue flagged at a specific call site.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	FlagKey  string   `json:"flag_key"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
}

// CheckFlags cross-references every flag-check call site found in source
// against the flag-state export and returns every Finding, sorted by file
// then line for deterministic output.
func CheckFlags(checks []FlagCheck, state FlagState) []Finding {
	var findings []Finding

	for _, c := range checks {
		status, known := state[c.FlagKey]
		if !known {
			findings = append(findings, Finding{
				Code:     "FS003",
				Severity: Warning,
				FlagKey:  c.FlagKey,
				File:     c.File,
				Line:     c.Line,
				Message: fmt.Sprintf(
					"flag %q is checked in code but does not appear in the flag-state file at all — likely deleted from the platform, or a typo'd key",
					c.FlagKey,
				),
			})
			continue
		}

		switch status {
		case FullyRolledOut:
			findings = append(findings, Finding{
				Code:     "FS001",
				Severity: Blocker,
				FlagKey:  c.FlagKey,
				File:     c.File,
				Line:     c.Line,
				Message:  fullyRolledOutMessage(c),
			})
		case Killed:
			findings = append(findings, Finding{
				Code:     "FS002",
				Severity: Blocker,
				FlagKey:  c.FlagKey,
				File:     c.File,
				Line:     c.Line,
				Message:  killedMessage(c),
			})
		case Active:
			// Still rolling out or actively toggled — not stale, no finding.
		}
	}

	sortFindings(findings)
	return findings
}

func fullyRolledOutMessage(c FlagCheck) string {
	if !c.IsIfCond {
		return fmt.Sprintf(
			"flag %q is fully_rolled_out (100%%) — this call always evaluates true now; the code depending on it is unconditional",
			c.FlagKey,
		)
	}
	if c.HasElse {
		return fmt.Sprintf(
			"flag %q is fully_rolled_out (100%%) — the if-branch is always taken now; the else-branch is dead code that can be deleted",
			c.FlagKey,
		)
	}
	return fmt.Sprintf(
		"flag %q is fully_rolled_out (100%%) — the if-condition always evaluates true now; the check itself can be removed and the branch body kept unconditionally",
		c.FlagKey,
	)
}

func killedMessage(c FlagCheck) string {
	if !c.IsIfCond {
		return fmt.Sprintf(
			"flag %q is killed (permanently 0%%) — this call always evaluates false now; the code depending on it is unreachable",
			c.FlagKey,
		)
	}
	if c.HasElse {
		return fmt.Sprintf(
			"flag %q is killed (permanently 0%%) — the if-branch is dead code that can be deleted; the else-branch is now unconditional",
			c.FlagKey,
		)
	}
	return fmt.Sprintf(
		"flag %q is killed (permanently 0%%) — the if-branch is dead code that can be deleted entirely",
		c.FlagKey,
	)
}
