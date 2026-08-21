package main

import (
	"strings"
	"testing"
)

func TestRenderTextEmpty(t *testing.T) {
	got := RenderText(nil)
	if got != "No unsafe retry configurations found." {
		t.Errorf("got %q", got)
	}
}

func TestRenderTextWithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "RS001", Severity: Blocker, Kind: KindRetryGo, File: "a.go", Line: 3, Message: "no backoff"},
	}
	got := RenderText(findings)
	if !strings.Contains(got, "RS001") || !strings.Contains(got, "a.go:3") || !strings.Contains(got, "no backoff") {
		t.Errorf("got %q", got)
	}
}

func TestRenderJSONEmptyIsEmptyArray(t *testing.T) {
	got, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(got) != "[]" {
		t.Errorf("got %q, want []", got)
	}
}

func TestRenderJSONWithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "RS002", Severity: Blocker, Kind: KindRetryGo, File: "a.go", Line: 7, Message: "no jitter"},
	}
	got, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{`"code": "RS002"`, `"file": "a.go"`, `"line": 7`} {
		if !strings.Contains(got, want) {
			t.Errorf("expected JSON to contain %q, got:\n%s", want, got)
		}
	}
}

func TestSortFindingsDeterministic(t *testing.T) {
	findings := []Finding{
		{File: "b.go", Line: 1, Code: "RS002"},
		{File: "b.go", Line: 1, Code: "RS001"},
		{File: "a.go", Line: 9, Code: "RS003"},
	}
	sortFindings(findings)
	if findings[0].File != "a.go" {
		t.Errorf("expected a.go first, got %+v", findings[0])
	}
	if findings[1].Code != "RS001" || findings[2].Code != "RS002" {
		t.Errorf("expected RS001 before RS002 within same file:line, got %+v", findings)
	}
}
