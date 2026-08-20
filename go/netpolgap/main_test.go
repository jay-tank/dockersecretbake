package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_UsageError(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "usage:") {
		t.Errorf("expected usage message, got %q", errBuf.String())
	}
}

func TestRun_MissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist.yaml"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
}

func TestRun_CleanExitsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/clean.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("expected exit code 0, got %d, stderr: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "No NetworkPolicy coverage gaps found.") {
		t.Errorf("unexpected stdout: %s", out.String())
	}
}

func TestRun_BlockerExitsOne(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/no-policy-namespace.yaml"}, &out, &errBuf)
	if code != 1 {
		t.Errorf("expected exit code 1, got %d, stderr: %s", code, errBuf.String())
	}
}

func TestRun_WarningOnlyExitsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/dead-policy.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Errorf("expected exit code 0 (warnings only), got %d, stderr: %s", code, errBuf.String())
	}
}

func TestRun_JSONOutput(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/uncovered-service.yaml", "--json"}, &out, &errBuf)
	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(out.String(), `"code": "NG002"`) {
		t.Errorf("expected JSON output with NG002, got: %s", out.String())
	}
}
