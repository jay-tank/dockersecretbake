package main

import (
	"strings"
	"testing"
)

func TestRenderText_Clean(t *testing.T) {
	out := RenderText(nil)
	if out != "No depends_on/healthcheck gaps found." {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderText_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "CH001", Severity: Blocker, Service: "api", DependsOn: "db", Message: "test message"},
	}
	out := RenderText(findings)
	if out == "" {
		t.Fatal("expected non-empty output")
	}
	if !strings.Contains(out, "CH001") || !strings.Contains(out, "api -> db") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderJSON_Empty(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "[]" {
		t.Errorf("expected empty JSON array, got %q", out)
	}
}

func TestRenderJSON_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "CH001", Severity: Blocker, Service: "api", DependsOn: "db", Message: "test message"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, `"code": "CH001"`) {
		t.Errorf("unexpected JSON: %s", out)
	}
}

func TestSortFindings_Deterministic(t *testing.T) {
	findings := []Finding{
		{Code: "CH002", Service: "b", DependsOn: "z"},
		{Code: "CH001", Service: "a", DependsOn: "y"},
		{Code: "CH001", Service: "a", DependsOn: "x"},
	}
	sortFindings(findings)
	if findings[0].DependsOn != "x" || findings[1].DependsOn != "y" || findings[2].Service != "b" {
		t.Errorf("unexpected sort order: %+v", findings)
	}
}
