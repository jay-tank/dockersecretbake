package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestWriteTextNoFindings(t *testing.T) {
	var buf bytes.Buffer
	WriteText(&buf, nil)
	if !strings.Contains(buf.String(), "no drift detected") {
		t.Errorf("expected no-drift message, got %q", buf.String())
	}
}

func TestWriteTextWithFindings(t *testing.T) {
	findings := []Finding{{
		Rule: RuleDrifted, Severity: SeverityBlocker, Key: "k", Kind: "Deployment",
		Namespace: "ns", Name: "app", Message: "1 field(s) differ from desired state",
		Changes: []FieldChange{{Path: "spec.replicas", Desired: 3, Live: 5}},
	}}
	var buf bytes.Buffer
	WriteText(&buf, findings)
	out := buf.String()
	for _, want := range []string{"DRIFT001", "blocker", "Deployment/ns/app", "spec.replicas", "desired=3", "live=5"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestWriteJSONRoundTrips(t *testing.T) {
	findings := []Finding{{
		Rule: RuleMissing, Severity: SeverityWarn, Key: "k", Kind: "ConfigMap", Name: "cm",
		Message: "declared in desired state but not found in live cluster",
	}}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, findings); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var out []map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if len(out) != 1 || out[0]["rule"] != "DRIFT002" {
		t.Errorf("unexpected JSON: %v", out)
	}
}

func TestHasBlocking(t *testing.T) {
	cases := []struct {
		name     string
		findings []Finding
		strict   bool
		want     bool
	}{
		{"none", nil, false, false},
		{"blocker", []Finding{{Severity: SeverityBlocker}}, false, true},
		{"warn", []Finding{{Severity: SeverityWarn}}, false, true},
		{"info-non-strict", []Finding{{Severity: SeverityInfo}}, false, false},
		{"info-strict", []Finding{{Severity: SeverityInfo}}, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HasBlocking(c.findings, c.strict); got != c.want {
				t.Errorf("HasBlocking() = %v, want %v", got, c.want)
			}
		})
	}
}
