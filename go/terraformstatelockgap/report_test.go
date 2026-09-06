package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderTextEmpty(t *testing.T) {
	out := RenderText(nil)
	if !strings.Contains(out, "No missing state-locking configuration") {
		t.Errorf("unexpected clean text output: %q", out)
	}
}

func TestRenderTextFinding(t *testing.T) {
	findings := []Finding{{Code: "TL001", Severity: Blocker, File: "main.tf", Line: 2, Backend: "s3", Message: "no locking configured"}}
	out := RenderText(findings)
	if !strings.Contains(out, "TL001") || !strings.Contains(out, "main.tf:2") || !strings.Contains(out, "blocker") {
		t.Errorf("unexpected text output: %q", out)
	}
}

func TestRenderJSONEmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	var v []Finding
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(v) != 0 {
		t.Errorf("expected empty array, got %v", v)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("expected literal [], got %q", out)
	}
}

func TestRenderJSONRoundtrip(t *testing.T) {
	findings := []Finding{{Code: "TL001", Severity: Blocker, File: "main.tf", Line: 2, Backend: "s3", Message: "no locking configured"}}
	out, err := RenderJSON(findings)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	var v []Finding
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(v) != 1 || v[0].Code != "TL001" {
		t.Errorf("unexpected roundtrip: %+v", v)
	}
}
