package main

import (
	"strings"
	"testing"
)

func TestRenderTextNoFindings(t *testing.T) {
	out := RenderText(nil)
	if out != "No unindexed foreign-key columns found." {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderTextIncludesCodeAndSeverity(t *testing.T) {
	findings := []Finding{
		{Code: "DI001", Severity: Blocker, Message: "boom", File: "a.sql", Line: 5},
	}
	out := RenderText(findings)
	if !strings.Contains(out, "DI001") || !strings.Contains(out, "blocker") || !strings.Contains(out, "a.sql:5") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderJSONEmptyIsEmptyArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("expected empty JSON array, got %q", out)
	}
}

func TestRenderJSONRoundTripsFields(t *testing.T) {
	findings := []Finding{
		{Code: "DI002", Severity: Warning, Message: "msg", Table: "t", Column: "c", File: "a.sql", Line: 3},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{`"code": "DI002"`, `"severity": "warning"`, `"table": "t"`, `"column": "c"`} {
		if !strings.Contains(out, want) {
			t.Errorf("expected JSON to contain %q, got:\n%s", want, out)
		}
	}
}

func TestSortFindingsOrdersByFileThenLine(t *testing.T) {
	findings := []Finding{
		{File: "b.sql", Line: 1, Code: "DI001"},
		{File: "a.sql", Line: 5, Code: "DI001"},
		{File: "a.sql", Line: 1, Code: "DI002"},
	}
	sortFindings(findings)
	if findings[0].File != "a.sql" || findings[0].Line != 1 {
		t.Errorf("unexpected sort order: %+v", findings)
	}
	if findings[1].File != "a.sql" || findings[1].Line != 5 {
		t.Errorf("unexpected sort order: %+v", findings)
	}
	if findings[2].File != "b.sql" {
		t.Errorf("unexpected sort order: %+v", findings)
	}
}
