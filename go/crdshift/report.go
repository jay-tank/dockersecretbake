package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// CheckManifest diffs every consecutive pair of declared schema versions in
// a CRD manifest and returns every unsafe-migration Finding across all pairs.
func CheckManifest(manifest *CRDManifest) []Finding {
	var all []Finding
	versions := manifest.Spec.Versions

	for i := 0; i+1 < len(versions); i++ {
		from := versions[i]
		to := versions[i+1]
		changes := DiffSchemas(from.Schema.OpenAPIV3Schema, to.Schema.OpenAPIV3Schema)
		all = append(all, ApplyRules(changes, from.Name, to.Name)...)
	}

	return all
}

// RenderText formats findings for a human reading a terminal.
func RenderText(findings []Finding) string {
	if len(findings) == 0 {
		return "No unsafe schema migrations found."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Found %d unsafe migration(s):\n\n", len(findings))
	for _, f := range findings {
		fmt.Fprintf(&b, "  [%s] (%s -> %s) %s\n", f.Code, f.FromVersion, f.ToVersion, f.Message)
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
