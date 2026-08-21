package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	got := RenderText(nil)
	if !strings.Contains(got, "No CronJob concurrency-overlap risks found") {
		t.Errorf("got %q", got)
	}
}

func TestRenderText_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "CO001", Severity: Blocker, Object: "cronjob/x", Namespace: "ns", Message: "danger"},
	}
	got := RenderText(findings)
	if !strings.Contains(got, "CO001") || !strings.Contains(got, "cronjob/x") || !strings.Contains(got, "danger") {
		t.Errorf("got %q", got)
	}
}

func TestRenderJSON_EmptyIsArray(t *testing.T) {
	got, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var v []Finding
	if err := json.Unmarshal([]byte(got), &v); err != nil {
		t.Fatalf("output isn't valid JSON array: %v (%q)", err, got)
	}
	if len(v) != 0 {
		t.Errorf("got %v, want empty", v)
	}
}

func TestRenderJSON_RoundTrips(t *testing.T) {
	findings := []Finding{
		{Code: "CO002", Severity: Warning, Object: "cronjob/y", Namespace: "ns", Message: "hmm"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var v []Finding
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(v) != 1 || v[0].Code != "CO002" {
		t.Errorf("got %+v", v)
	}
}

func TestSortFindings_Deterministic(t *testing.T) {
	findings := []Finding{
		{Code: "CO002", Namespace: "b", Object: "cronjob/z"},
		{Code: "CO001", Namespace: "a", Object: "cronjob/y"},
		{Code: "CO001", Namespace: "a", Object: "cronjob/x"},
	}
	sortFindings(findings)
	if findings[0].Object != "cronjob/x" || findings[1].Object != "cronjob/y" || findings[2].Object != "cronjob/z" {
		t.Errorf("got %+v", findings)
	}
}
