package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func sampleRanked() []RankedFile {
	return []RankedFile{
		{File: "a.go", Coverage: 0, Churn: 20, Score: 2000},
		{File: "b.go", Coverage: 50, Churn: 10, Score: 500},
		{File: "c.go", Coverage: 100, Churn: 5, Score: 0},
	}
}

func TestRenderText(t *testing.T) {
	out := RenderText(sampleRanked(), 0)
	if !strings.Contains(out, "a.go") || !strings.Contains(out, "c.go") {
		t.Fatalf("expected all files in output, got:\n%s", out)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 4 { // header + 3 rows
		t.Fatalf("expected 4 lines, got %d:\n%s", len(lines), out)
	}
}

func TestRenderText_TopLimit(t *testing.T) {
	out := RenderText(sampleRanked(), 1)
	if strings.Contains(out, "b.go") || strings.Contains(out, "c.go") {
		t.Fatalf("expected only top 1 entry, got:\n%s", out)
	}
	if !strings.Contains(out, "a.go") {
		t.Fatalf("expected a.go in output, got:\n%s", out)
	}
}

func TestRenderText_Empty(t *testing.T) {
	out := RenderText(nil, 0)
	if out != "No files to rank." {
		t.Fatalf("unexpected empty output: %q", out)
	}
}

func TestRenderJSON(t *testing.T) {
	out, err := RenderJSON(sampleRanked(), 0)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	var parsed []RankedFile
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if len(parsed) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(parsed))
	}
	if parsed[0].File != "a.go" {
		t.Fatalf("expected a.go first, got %s", parsed[0].File)
	}
}

func TestRenderJSON_TopLimit(t *testing.T) {
	out, err := RenderJSON(sampleRanked(), 2)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	var parsed []RankedFile
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(parsed) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(parsed))
	}
}
