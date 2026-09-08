package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderText_Empty(t *testing.T) {
	out := RenderText(nil)
	if !strings.Contains(out, "No missing dead-letter-queue configuration found") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderText_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "CD001", Severity: Blocker, File: "a.tf", Line: 1, Kind: "sqs", Name: "orders", Message: "msg"},
	}
	out := RenderText(findings)
	if !strings.Contains(out, "CD001") || !strings.Contains(out, "a.tf:1") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestRenderJSON_EmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	var v []Finding
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("expected valid JSON array, got %q: %v", out, err)
	}
	if v == nil || len(v) != 0 {
		t.Errorf("expected empty array, got %+v", v)
	}
}

func TestRenderJSON_RoundTrip(t *testing.T) {
	findings := []Finding{
		{Code: "CD003", Severity: Blocker, File: "b.py", Line: 4, Kind: "rabbitmq", Name: "orders", Message: "msg"},
	}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatal(err)
	}
	var v []Finding
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].Code != "CD003" {
		t.Errorf("unexpected round-trip: %+v", v)
	}
}
