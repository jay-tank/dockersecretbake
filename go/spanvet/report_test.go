package main

import (
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	out := RenderText(nil)
	if out != "No uninstrumented entrypoints found." {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRenderText_SortsDeterministically(t *testing.T) {
	findings := []Finding{
		{Code: "OS001", Severity: Blocker, File: "b.go", Line: 2, Message: "m2"},
		{Code: "OS001", Severity: Blocker, File: "a.go", Line: 5, Message: "m1"},
	}
	out := RenderText(findings)
	if strings.Index(out, "a.go") > strings.Index(out, "b.go") {
		t.Fatalf("expected a.go before b.go, got: %s", out)
	}
}

func TestRenderJSON_EmptyIsEmptyArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Fatalf("expected empty JSON array, got %q", out)
	}
}

func TestRenderJSON_ContainsFields(t *testing.T) {
	findings := []Finding{{Code: "OS001", Severity: Blocker, File: "a.go", Line: 1, Message: "m", Object: "func f"}}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{`"code": "OS001"`, `"severity": "blocker"`, `"file": "a.go"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected JSON to contain %q, got: %s", want, out)
		}
	}
}
