package main

import (
	"strings"
	"testing"
)

func TestRenderTextEmpty(t *testing.T) {
	out := RenderText(nil)
	if !strings.Contains(out, "No missing-duration alerting rules found.") {
		t.Errorf("unexpected output for no findings: %q", out)
	}
}

func TestRenderTextFindings(t *testing.T) {
	findings := []Finding{
		{Code: "AD001", Severity: Blocker, AlertName: "PagingNoFor", Group: "g1", File: "rules.yml", Message: "msg"},
	}
	out := RenderText(findings)
	if !strings.Contains(out, "AD001") || !strings.Contains(out, "PagingNoFor") || !strings.Contains(out, "rules.yml") {
		t.Errorf("unexpected text output: %q", out)
	}
}

func TestRenderJSON(t *testing.T) {
	findings := []Finding{
		{Code: "AD002", Severity: Warning, AlertName: "LowNoFor", Group: "g1", File: "rules.yml", Message: "msg"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "\"AD002\"") || !strings.Contains(out, "\"LowNoFor\"") {
		t.Errorf("unexpected JSON output: %q", out)
	}
}

func TestRenderJSONEmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("expected empty JSON array, got %q", out)
	}
}
