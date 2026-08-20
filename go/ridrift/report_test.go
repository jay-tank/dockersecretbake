package main

import (
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	got := RenderText(nil)
	if got != "No commitment drift found." {
		t.Fatalf("unexpected text: %q", got)
	}
}

func TestRenderText_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "RD001", Severity: Blocker, CommitmentID: "ri-1", Message: "underused", EstimatedWaste: 100},
	}
	got := RenderText(findings)
	if !strings.Contains(got, "RD001") || !strings.Contains(got, "ri-1") || !strings.Contains(got, "BLOCKER") {
		t.Fatalf("unexpected text: %q", got)
	}
}

func TestRenderJSON_EmptyIsArray(t *testing.T) {
	got, err := RenderJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "[]" {
		t.Fatalf("expected empty JSON array, got %q", got)
	}
}

func TestRenderJSON_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "RD002", Severity: Warn, CommitmentID: "sp-1", Message: "gap", EstimatedWaste: 42.5},
	}
	got, err := RenderJSON(findings)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"code": "RD002"`) || !strings.Contains(got, `"commitmentId": "sp-1"`) {
		t.Fatalf("unexpected JSON: %s", got)
	}
}
