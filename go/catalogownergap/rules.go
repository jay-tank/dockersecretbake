package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warn    Severity = "warn"
)

// Finding is one catalog-info.yaml issue flagged by catalogownergap.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Path     string   `json:"path"`
}

var placeholderOwners = map[string]bool{
	"":                 true,
	"todo":             true,
	"unknown":          true,
	"team-placeholder": true,
}

// CheckEntity applies catalogownergap's v0.1 rules (CO001-CO004) to a single
// parsed entity and returns the resulting Findings.
func CheckEntity(e *Entity, path string) []Finding {
	var findings []Finding

	// CO002: required top-level fields. Checked first — if these are
	// missing, Backstage won't ingest the entity at all, so we still run
	// the other checks (best-effort) but CO002 always fires independently.
	if !e.hasField("apiVersion") || e.APIVersion == "" {
		findings = append(findings, Finding{
			Code:     "CO002",
			Severity: Blocker,
			Path:     path,
			Message:  "missing required field 'apiVersion' — Backstage will fail to ingest this entity",
		})
	}
	if !e.hasField("kind") || e.Kind == "" {
		findings = append(findings, Finding{
			Code:     "CO002",
			Severity: Blocker,
			Path:     path,
			Message:  "missing required field 'kind' — Backstage will fail to ingest this entity",
		})
	}
	if !e.hasField("metadata.name") || e.Metadata.Name == "" {
		findings = append(findings, Finding{
			Code:     "CO002",
			Severity: Blocker,
			Path:     path,
			Message:  "missing required field 'metadata.name' — Backstage will fail to ingest this entity",
		})
	}

	// CO001: owner presence/placeholder check.
	if !e.hasField("spec.owner") || placeholderOwners[normalizeOwner(e.Spec.Owner)] {
		findings = append(findings, Finding{
			Code:     "CO001",
			Severity: Blocker,
			Path:     path,
			Message:  fmt.Sprintf("spec.owner is missing or a placeholder value (%q) — this entity has no accountable owner", e.Spec.Owner),
		})
	}

	// CO003/CO004 only apply to Component entities.
	if e.Kind == "Component" {
		if !e.hasField("spec.type") || e.Spec.Type == "" {
			findings = append(findings, Finding{
				Code:     "CO003",
				Severity: Warn,
				Path:     path,
				Message:  "Component has no spec.type set",
			})
		}

		if !e.hasField("spec.lifecycle") || !standardLifecycles[e.Spec.Lifecycle] {
			findings = append(findings, Finding{
				Code:     "CO004",
				Severity: Warn,
				Path:     path,
				Message:  fmt.Sprintf("Component spec.lifecycle is missing or non-standard (%q) — expected one of experimental/production/deprecated", e.Spec.Lifecycle),
			})
		}
	}

	return findings
}

var standardLifecycles = map[string]bool{
	"experimental": true,
	"production":   true,
	"deprecated":   true,
}

func normalizeOwner(owner string) string {
	// Lowercase, no trimming beyond what YAML already gives us — kept as a
	// separate function so the placeholder set stays easy to extend.
	out := make([]byte, 0, len(owner))
	for i := 0; i < len(owner); i++ {
		c := owner[i]
		if c >= 'A' && c <= 'Z' {
			c = c - 'A' + 'a'
		}
		out = append(out, c)
	}
	return string(out)
}
