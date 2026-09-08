package main

import (
	"strings"
	"testing"
)

func TestRenderTextEmpty(t *testing.T) {
	got := RenderText(nil)
	if got != "No connection pool max-lifetime gaps found." {
		t.Errorf("got %q", got)
	}
}

func TestRenderTextWithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "DP001", Severity: Blocker, Message: "no max lifetime set", File: "a.go", Line: 3, Language: LangGo},
	}
	got := RenderText(findings)
	if !strings.Contains(got, "DP001") || !strings.Contains(got, "a.go:3") {
		t.Errorf("got %q", got)
	}
}

func TestRenderJSONEmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("got %q, want []", out)
	}
}

func TestRenderJSONWithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "DP001", Severity: Blocker, Message: "no max lifetime set", File: "a.go", Line: 3, Language: LangGo},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if !strings.Contains(out, `"DP001"`) || !strings.Contains(out, `"a.go"`) {
		t.Errorf("got %q", out)
	}
}

func TestSortFindingsOrdersByFileThenLine(t *testing.T) {
	findings := []Finding{
		{File: "b.go", Line: 1, Code: "DP001"},
		{File: "a.go", Line: 5, Code: "DP001"},
		{File: "a.go", Line: 2, Code: "DP001"},
	}
	sortFindings(findings)
	if findings[0].File != "a.go" || findings[0].Line != 2 {
		t.Errorf("bad order: %+v", findings)
	}
	if findings[1].Line != 5 {
		t.Errorf("bad order: %+v", findings)
	}
	if findings[2].File != "b.go" {
		t.Errorf("bad order: %+v", findings)
	}
}
