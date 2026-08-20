package main

import (
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	got := RenderText(nil)
	if got != "No NetworkPolicy coverage gaps found." {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestRenderText_SortsDeterministically(t *testing.T) {
	findings := []Finding{
		{Code: "NG003", Namespace: "zzz", Object: "networkpolicy/b", Severity: Warning, Message: "m"},
		{Code: "NG001", Namespace: "aaa", Object: "namespace/aaa", Severity: Blocker, Message: "m"},
	}
	got := RenderText(findings)
	aIdx := strings.Index(got, "namespace/aaa")
	bIdx := strings.Index(got, "networkpolicy/b")
	if aIdx == -1 || bIdx == -1 || aIdx > bIdx {
		t.Errorf("expected aaa namespace finding before zzz, got:\n%s", got)
	}
}

func TestRenderJSON_EmptyIsEmptyArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("expected empty JSON array, got %q", out)
	}
}

func TestRenderJSON_ContainsFields(t *testing.T) {
	findings := []Finding{
		{Code: "NG001", Namespace: "checkout", Object: "namespace/checkout", Severity: Blocker, Message: "no policy"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{`"code": "NG001"`, `"severity": "blocker"`, `"namespace": "checkout"`} {
		if !strings.Contains(out, want) {
			t.Errorf("expected JSON to contain %q, got:\n%s", want, out)
		}
	}
}
