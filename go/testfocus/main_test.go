package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestRun_Usage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("expected usage message, got %q", stderr.String())
	}
}

func TestRun_MissingCoverageFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"rank"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_UnknownFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"rank", "--coverage=testdata/coverage.out", "--bogus"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_CoverageFileNotFound(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"rank", "--coverage=testdata/does-not-exist.out"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_BadTopValue(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"rank", "--coverage=testdata/coverage.out", "--top=notanumber"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

// TestRun_Rank_ExitsZeroRegardlessOfFindings verifies the CLI's documented
// exit-code philosophy: 0 whenever it ran successfully, even with a file
// at 0% coverage in the worklist.
func TestRun_Rank_ExitsZeroRegardlessOfFindings(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"rank", "--coverage=testdata/coverage.out", "--repo=."}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "baz.go") {
		t.Fatalf("expected baz.go (0%% coverage) in output, got:\n%s", stdout.String())
	}
}

func TestRun_Rank_JSON(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"rank", "--coverage=testdata/coverage.out", "--repo=.", "--json", "--top=2"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stderr: %s", code, stderr.String())
	}
	var parsed []RankedFile
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout.String())
	}
	if len(parsed) != 2 {
		t.Fatalf("expected 2 entries (--top=2), got %d", len(parsed))
	}
}
