package main

import (
	"strings"
	"testing"
)

func TestRenderTextEmpty(t *testing.T) {
	got := RenderText(nil)
	if !strings.Contains(got, "No secret-shaped ENV/ARG instructions found.") {
		t.Errorf("got %q", got)
	}
}

func TestRenderTextSortedDeterministic(t *testing.T) {
	findings := []Finding{
		{Code: "DB002", Severity: Warning, Key: "B", File: "b/Dockerfile", Line: 3, Message: "m2"},
		{Code: "DB001", Severity: Blocker, Key: "A", File: "a/Dockerfile", Line: 1, Message: "m1"},
	}
	got := RenderText(findings)
	idxA := strings.Index(got, "a/Dockerfile")
	idxB := strings.Index(got, "b/Dockerfile")
	if idxA == -1 || idxB == -1 || idxA > idxB {
		t.Errorf("expected a/Dockerfile before b/Dockerfile, got:\n%s", got)
	}
	if !strings.Contains(got, "DB001") || !strings.Contains(got, "DB002") {
		t.Errorf("expected both codes present, got:\n%s", got)
	}
}

func TestRenderJSONEmptyIsArray(t *testing.T) {
	got, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(got) != "[]" {
		t.Errorf("got %q, want []", got)
	}
}

func TestRenderJSONContainsFields(t *testing.T) {
	findings := []Finding{
		{Code: "DB001", Severity: Blocker, Key: "DB_PASSWORD", File: "Dockerfile", Line: 3, Message: "msg"},
	}
	got, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{`"code": "DB001"`, `"severity": "blocker"`, `"key": "DB_PASSWORD"`} {
		if !strings.Contains(got, want) {
			t.Errorf("expected JSON to contain %q, got:\n%s", want, got)
		}
	}
}
