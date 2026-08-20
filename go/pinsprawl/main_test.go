package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_ConflictExitsOne(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/conflict"}, &out, &errOut)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "PS001") {
		t.Fatalf("expected PS001 in output, got: %s", out.String())
	}
}

func TestRun_CleanExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/clean"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d; stderr=%s", code, errOut.String())
	}
}

func TestRun_UnpinnedExitsZeroWithWarning(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/unpinned"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected exit 0 (warn only), got %d; stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "PS002") {
		t.Fatalf("expected PS002 in output, got: %s", out.String())
	}
}

func TestRun_JSONOutput(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/conflict", "--json"}, &out, &errOut)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.Contains(out.String(), "\"rule\"") {
		t.Fatalf("expected JSON output, got: %s", out.String())
	}
}

func TestRun_BadArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_MissingDir(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
