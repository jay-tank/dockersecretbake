package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_safeManifest_exitsZero(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/safe.yaml"}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "No unsafe") {
		t.Errorf("stdout = %q, want a clean-bill-of-health message", stdout.String())
	}
}

func TestRun_unsafeManifest_exitsOneAndListsAllThreeCodes(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/unsafe.yaml"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("exit code = %d, want 1; stderr: %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"CS001", "CS002", "CS003"} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %s: %s", want, out)
		}
	}
}

func TestRun_unsafeManifest_jsonFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/unsafe.yaml", "--json"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "CS001") || !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Errorf("expected JSON array output containing CS001, got: %s", stdout.String())
	}
}

func TestRun_missingFile_exitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"check", "testdata/does-not-exist.yaml"}, &stdout, &stderr)

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

func TestRun_missingArgs_exitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{}, &stdout, &stderr)

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}
