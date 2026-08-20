package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_CleanExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/clean.csv"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "No commitment drift found.") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
}

func TestRun_WastefulExitsOne(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/wasteful.csv"}, &out, &errOut)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "RD001") {
		t.Fatalf("expected RD001 in output: %s", out.String())
	}
}

func TestRun_JSONFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/wasteful.csv", "--json"}, &out, &errOut)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d, stderr=%s", code, errOut.String())
	}
	if !strings.HasPrefix(strings.TrimSpace(out.String()), "[") {
		t.Fatalf("expected JSON array output: %s", out.String())
	}
}

func TestRun_CustomThresholdFlags(t *testing.T) {
	var out, errOut bytes.Buffer
	// Lower thresholds enough that wasteful.csv no longer trips any rule.
	code := run([]string{"check", "testdata/wasteful.csv", "--min-utilization", "30", "--min-coverage", "40"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected exit 0 with lowered thresholds, got %d: stdout=%s stderr=%s", code, out.String(), errOut.String())
	}
}

func TestRun_MissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist.csv"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_BadUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_UnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/clean.csv", "--nope"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_InvalidThresholdValue(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/clean.csv", "--min-utilization", "notanumber"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
