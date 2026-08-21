package main

import (
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	out := RenderText(nil, "sha256:aaa", "sha256:aaa")
	if !strings.Contains(out, "OK") {
		t.Fatalf("expected OK in output, got: %s", out)
	}
}

func TestRenderText_WithFinding(t *testing.T) {
	findings := []Finding{{Rule: RuleTFSourceMismatch, Severity: SeverityBlocker, Message: "stale"}}
	out := RenderText(findings, "sha256:aaa", "sha256:bbb")
	if !strings.Contains(out, "TP001") {
		t.Fatalf("expected TP001 in output, got: %s", out)
	}
	if !strings.Contains(out, "sha256:aaa") || !strings.Contains(out, "sha256:bbb") {
		t.Fatalf("expected both hashes in output, got: %s", out)
	}
}

func TestRenderJSON_NoFindings(t *testing.T) {
	out, err := RenderJSON(nil, "sha256:aaa", "sha256:aaa", "sha256:plan")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"stale": false`) {
		t.Fatalf("expected stale:false in JSON, got: %s", out)
	}
	if !strings.Contains(out, `"findings": []`) {
		t.Fatalf("expected empty findings array, got: %s", out)
	}
}

func TestRenderJSON_WithFinding(t *testing.T) {
	findings := []Finding{{Rule: RuleTFSourceMismatch, Severity: SeverityBlocker, Message: "stale"}}
	out, err := RenderJSON(findings, "sha256:aaa", "sha256:bbb", "sha256:plan")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"stale": true`) {
		t.Fatalf("expected stale:true in JSON, got: %s", out)
	}
	if !strings.Contains(out, "TP001") {
		t.Fatalf("expected TP001 in JSON, got: %s", out)
	}
}
