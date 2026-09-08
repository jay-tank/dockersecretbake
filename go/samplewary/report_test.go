package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	got := RenderText(nil)
	if !strings.Contains(got, "no log-sampling gaps found") {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestRenderText_WithFindingsSortedAndCounted(t *testing.T) {
	findings := []Finding{
		{Rule: "LS002", Severity: Warning, File: "b.py", Line: 5, Message: "warn"},
		{Rule: "LS001", Severity: Blocker, File: "a.go", Line: 3, Message: "blocker"},
	}
	got := RenderText(findings)
	if !strings.Contains(got, "BLOCKER") || !strings.Contains(got, "WARNING") {
		t.Errorf("expected both severities rendered, got: %s", got)
	}
	if strings.Index(got, "a.go") > strings.Index(got, "b.py") {
		t.Errorf("expected a.go to sort before b.py, got: %s", got)
	}
	if !strings.Contains(got, "1 blocker(s), 1 warning(s)") {
		t.Errorf("expected summary counts, got: %s", got)
	}
}

func TestRenderJSON_RoundTrips(t *testing.T) {
	findings := []Finding{{Rule: "LS001", Severity: Blocker, File: "a.go", Line: 3, Message: "m"}}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("RenderJSON failed: %v", err)
	}
	var back []Finding
	if err := json.Unmarshal([]byte(out), &back); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(back) != 1 || back[0].Rule != "LS001" {
		t.Errorf("unexpected round-trip: %+v", back)
	}
}

func TestRenderJSON_EmptyIsEmptyArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("RenderJSON failed: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("expected empty array, got %q", out)
	}
}
