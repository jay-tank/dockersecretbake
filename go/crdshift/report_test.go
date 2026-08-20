package main

import (
	"strings"
	"testing"
)

func TestCheckManifest_walksConsecutiveVersionPairs(t *testing.T) {
	manifest := &CRDManifest{}
	manifest.Spec.Versions = []CRDVersion{
		{Name: "v1"},
		{Name: "v2"},
		{Name: "v3"},
	}
	manifest.Spec.Versions[0].Schema.OpenAPIV3Schema = &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"a": {Type: "integer"}},
	}
	manifest.Spec.Versions[1].Schema.OpenAPIV3Schema = &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"a": {Type: "string"}}, // v1->v2: type change
	}
	manifest.Spec.Versions[2].Schema.OpenAPIV3Schema = &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{}, // v2->v3: field removed
	}

	findings := CheckManifest(manifest)

	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	codes := map[string]bool{findings[0].Code: true, findings[1].Code: true}
	if !codes["CS003"] || !codes["CS001"] {
		t.Errorf("expected both CS001 and CS003, got %+v", findings)
	}
}

func TestCheckManifest_singleVersion_noFindings(t *testing.T) {
	manifest := &CRDManifest{}
	manifest.Spec.Versions = []CRDVersion{{Name: "v1"}}
	manifest.Spec.Versions[0].Schema.OpenAPIV3Schema = &SchemaNode{Type: "object"}

	findings := CheckManifest(manifest)

	if len(findings) != 0 {
		t.Errorf("got %d findings for a single version, want 0", len(findings))
	}
}

func TestRenderText_includesCodeAndMessage(t *testing.T) {
	findings := []Finding{
		{Code: "CS001", Severity: Blocker, Path: "color", FromVersion: "v1", ToVersion: "v2", Message: "Field 'color' removed"},
	}

	out := RenderText(findings)

	if !strings.Contains(out, "CS001") {
		t.Errorf("output missing finding code: %q", out)
	}
	if !strings.Contains(out, "Field 'color' removed") {
		t.Errorf("output missing message: %q", out)
	}
}

func TestRenderText_noFindings(t *testing.T) {
	out := RenderText(nil)
	if !strings.Contains(strings.ToLower(out), "no unsafe") {
		t.Errorf("expected a clean-bill-of-health message, got: %q", out)
	}
}

func TestRenderJSON_roundTrips(t *testing.T) {
	findings := []Finding{
		{Code: "CS003", Severity: Blocker, Path: "size", FromVersion: "v1", ToVersion: "v2", Message: "type changed"},
	}

	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if !strings.Contains(out, `"code": "CS003"`) && !strings.Contains(out, `"code":"CS003"`) {
		t.Errorf("JSON output missing code field: %s", out)
	}
}
