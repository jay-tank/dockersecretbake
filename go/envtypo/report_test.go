package main

import (
	"strings"
	"testing"
)

func TestRenderTextEmpty(t *testing.T) {
	out := RenderText(nil)
	if !strings.Contains(out, "no near-miss") {
		t.Errorf("expected clean message, got %q", out)
	}
}

func TestRenderTextIncludesOccurrences(t *testing.T) {
	findings := []Finding{
		{
			Code:     "EV001",
			Severity: SeverityBlocker,
			NameA:    "JWT_SECRET",
			NameB:    "JWT_SECERT",
			Distance: 2,
			OccursA:  []Occurrence{occ("JWT_SECRET", "a.go", 1)},
			OccursB:  []Occurrence{occ("JWT_SECERT", "b.go", 5)},
			Message:  "test message",
		},
	}
	out := RenderText(findings)
	for _, want := range []string{"EV001", "JWT_SECRET", "JWT_SECERT", "a.go:1", "b.go:5", "blocker"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestRenderJSONRoundTrips(t *testing.T) {
	findings := []Finding{
		{Code: "EV002", Severity: SeverityWarning, NameA: "A", NameB: "B", Distance: 1},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if !strings.Contains(out, "EV002") {
		t.Errorf("expected JSON to contain EV002, got %s", out)
	}
}

func TestRenderJSONEmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("expected empty JSON array, got %q", out)
	}
}
