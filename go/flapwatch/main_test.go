package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunUsageError(t *testing.T) {
	code, _, stderr := runCLI(t)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
	if !strings.Contains(stderr, "usage:") {
		t.Errorf("expected usage message, got %q", stderr)
	}
}

func TestRunMissingPath(t *testing.T) {
	code, _, _ := runCLI(t, "check", filepath.Join("testdata", "does-not-exist"))
	if code != 2 {
		t.Errorf("expected exit 2 for missing path, got %d", code)
	}
}

func TestRunInvalidYAML(t *testing.T) {
	code, _, stderr := runCLI(t, "check", filepath.Join("testdata", "invalid", "bad.yml"))
	if code != 2 {
		t.Errorf("expected exit 2 for invalid YAML, got %d", code)
	}
	if stderr == "" {
		t.Errorf("expected an error message on stderr")
	}
}

func TestRunNoGroupsKey(t *testing.T) {
	code, _, stderr := runCLI(t, "check", filepath.Join("testdata", "invalid", "nogroups.yml"))
	if code != 2 {
		t.Errorf("expected exit 2 for missing groups: key, got %d", code)
	}
	if !strings.Contains(stderr, "groups") {
		t.Errorf("expected error mentioning groups:, got %q", stderr)
	}
}

func TestRunAD001Blocks(t *testing.T) {
	code, stdout, _ := runCLI(t, "check", filepath.Join("testdata", "ad001"))
	if code != 1 {
		t.Errorf("expected exit 1 (blocker), got %d", code)
	}
	if !strings.Contains(stdout, "AD001") {
		t.Errorf("expected AD001 in output, got %q", stdout)
	}
}

func TestRunAD002WarnsOnly(t *testing.T) {
	code, stdout, _ := runCLI(t, "check", filepath.Join("testdata", "ad002"))
	if code != 0 {
		t.Errorf("expected exit 0 (warning only, non-strict), got %d", code)
	}
	if !strings.Contains(stdout, "AD002") {
		t.Errorf("expected AD002 in output, got %q", stdout)
	}
}

func TestRunAD002StrictBlocks(t *testing.T) {
	code, _, _ := runCLI(t, "check", filepath.Join("testdata", "ad002"), "--strict")
	if code != 1 {
		t.Errorf("expected exit 1 under --strict for AD002, got %d", code)
	}
}

func TestRunCleanIsZeroFindings(t *testing.T) {
	code, stdout, _ := runCLI(t, "check", filepath.Join("testdata", "clean"))
	if code != 0 {
		t.Errorf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "No missing-duration alerting rules found.") {
		t.Errorf("expected clean message, got %q", stdout)
	}
}

func TestRunRecordingOnlyIsClean(t *testing.T) {
	code, stdout, _ := runCLI(t, "check", filepath.Join("testdata", "recording-only"))
	if code != 0 {
		t.Errorf("expected exit 0 for recording-rule-only file, got %d", code)
	}
	if !strings.Contains(stdout, "No missing-duration alerting rules found.") {
		t.Errorf("expected clean message, got %q", stdout)
	}
}

func TestRunMixedSkipsRecordingRules(t *testing.T) {
	code, stdout, _ := runCLI(t, "check", filepath.Join("testdata", "mixed"), "--json")
	if code != 1 {
		t.Errorf("expected exit 1 (contains AD001), got %d", code)
	}
	if strings.Contains(stdout, "job:http_requests:rate5m") || strings.Contains(stdout, "job:node_load:avg") {
		t.Errorf("recording rule names leaked into findings: %q", stdout)
	}
	if !strings.Contains(stdout, "PagingAlertNoFor") || !strings.Contains(stdout, "LowPriorityNoFor") || !strings.Contains(stdout, "ZeroForAlert") {
		t.Errorf("expected all three alerting rules to be flagged: %q", stdout)
	}
}

func TestRunJSONOutput(t *testing.T) {
	code, stdout, _ := runCLI(t, "check", filepath.Join("testdata", "ad001"), "--json")
	if code != 1 {
		t.Errorf("expected exit 1, got %d", code)
	}
	if !strings.Contains(stdout, "\"code\": \"AD001\"") {
		t.Errorf("expected JSON with AD001 code, got %q", stdout)
	}
}

func TestRunUnknownFlag(t *testing.T) {
	code, _, stderr := runCLI(t, "check", filepath.Join("testdata", "clean"), "--bogus")
	if code != 2 {
		t.Errorf("expected exit 2 for unknown flag, got %d", code)
	}
	if !strings.Contains(stderr, "--bogus") {
		t.Errorf("expected error mentioning the flag, got %q", stderr)
	}
}
