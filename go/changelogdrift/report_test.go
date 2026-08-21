package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	out := RenderText(nil)
	if out != "No changelog drift found." {
		t.Errorf("got %q", out)
	}
}

func TestRenderText_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: CD001, Severity: Blocker, Manifest: "package.json", Message: "missing entry"},
	}
	out := RenderText(findings)
	if !strings.Contains(out, "CD001") || !strings.Contains(out, "package.json") {
		t.Errorf("got %q, missing expected content", out)
	}
}

func TestRenderText_SortsDeterministically(t *testing.T) {
	findings := []Finding{
		{Code: CD002, Manifest: "z.toml", Message: "b"},
		{Code: CD001, Manifest: "a.toml", Message: "a"},
	}
	out := RenderText(findings)
	aIdx := strings.Index(out, "a.toml")
	zIdx := strings.Index(out, "z.toml")
	if aIdx == -1 || zIdx == -1 || aIdx > zIdx {
		t.Errorf("expected a.toml before z.toml, got %q", out)
	}
}

func TestRenderJSON_EmptyIsEmptyArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var decoded []Finding
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("output not valid JSON: %v", err)
	}
	if len(decoded) != 0 {
		t.Errorf("got %d findings, want 0", len(decoded))
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("got %q, want []", out)
	}
}

func TestRenderJSON_RoundTrips(t *testing.T) {
	findings := []Finding{
		{Code: CD001, Severity: Blocker, Ecosystem: "npm", Manifest: "package.json", Version: "1.2.3", Message: "missing"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var decoded []Finding
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("output not valid JSON: %v", err)
	}
	if len(decoded) != 1 || decoded[0].Code != CD001 || decoded[0].Version != "1.2.3" {
		t.Fatalf("got %+v", decoded)
	}
}
