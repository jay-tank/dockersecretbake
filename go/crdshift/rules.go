package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
)

// Finding is one unsafe-migration issue flagged between two CRD versions.
type Finding struct {
	Code        string   `json:"code"`
	Severity    Severity `json:"severity"`
	Message     string   `json:"message"`
	Path        string   `json:"path"`
	FromVersion string   `json:"fromVersion"`
	ToVersion   string   `json:"toVersion"`
}

// ApplyRules interprets raw FieldChanges through crdshift's three v0.1
// safety rules and returns the resulting Findings. All three are blockers:
// there's no safe middle ground for a change that breaks objects already
// persisted under the older schema version.
func ApplyRules(changes []FieldChange, fromVersion, toVersion string) []Finding {
	var findings []Finding

	for _, c := range changes {
		switch c.Kind {
		case FieldRemoved:
			findings = append(findings, Finding{
				Code:        "CS001",
				Severity:    Blocker,
				Path:        c.Path,
				FromVersion: fromVersion,
				ToVersion:   toVersion,
				Message: fmt.Sprintf(
					"Field '%s' removed in version '%s' — objects already stored under version '%s' will be missing this field.",
					c.Path, toVersion, fromVersion,
				),
			})

		case FieldRequiredAdded:
			if !c.HasDefault {
				findings = append(findings, Finding{
					Code:        "CS002",
					Severity:    Blocker,
					Path:        c.Path,
					FromVersion: fromVersion,
					ToVersion:   toVersion,
					Message: fmt.Sprintf(
						"Field '%s' is newly required in version '%s' with no default — existing objects stored under version '%s' lack it and will fail validation.",
						c.Path, toVersion, fromVersion,
					),
				})
			}

		case FieldTypeChanged:
			findings = append(findings, Finding{
				Code:        "CS003",
				Severity:    Blocker,
				Path:        c.Path,
				FromVersion: fromVersion,
				ToVersion:   toVersion,
				Message: fmt.Sprintf(
					"Field '%s' changed type from '%s' to '%s' between version '%s' and '%s' — existing stored values won't parse under the new type.",
					c.Path, c.OldType, c.NewType, fromVersion, toVersion,
				),
			})

		case FieldAdded:
			// A plain optional field addition is always safe — no finding.
		}
	}

	return findings
}
