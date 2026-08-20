package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderTextEmpty(t *testing.T) {
	out := RenderText(nil)
	if out != "No stale flag checks found." {
		t.Errorf("got %q", out)
	}
}

func TestRenderTextFindings(t *testing.T) {
	findings := []Finding{
		{Code: "FS002", Severity: Blocker, File: "b.go", Line: 3, FlagKey: "x", Message: "dead"},
		{Code: "FS001", Severity: Blocker, File: "a.go", Line: 1, FlagKey: "y", Message: "always true"},
	}
	out := RenderText(findings)
	if !strings.Contains(out, "Found 2 stale flag finding(s):") {
		t.Errorf("missing count header: %q", out)
	}
	// a.go:1 should sort before b.go:3
	aIdx := strings.Index(out, "a.go:1")
	bIdx := strings.Index(out, "b.go:3")
	if aIdx == -1 || bIdx == -1 || aIdx > bIdx {
		t.Errorf("expected a.go before b.go, got %q", out)
	}
}

func TestRenderJSONEmptyIsEmptyArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("got %q, want []", out)
	}
}

func TestRenderJSONRoundTrip(t *testing.T) {
	findings := []Finding{
		{Code: "FS001", Severity: Blocker, File: "a.go", Line: 1, FlagKey: "y", Message: "always true"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded []Finding
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(decoded) != 1 || decoded[0].Code != "FS001" {
		t.Errorf("got %+v", decoded)
	}
}
