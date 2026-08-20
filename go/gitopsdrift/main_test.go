package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunUsageError(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run(nil, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "required") {
		t.Errorf("expected usage error message, got %q", errBuf.String())
	}
}

func TestRunBadDir(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--desired", "/nonexistent-xyz", "--live", "/nonexistent-xyz"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRunAgainstFixtures(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--desired", "testdata/desired", "--live", "testdata/live"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1 (drift found), got %d, stderr=%s", code, errBuf.String())
	}
	text := out.String()
	if !strings.Contains(text, "DRIFT001") {
		t.Errorf("expected DRIFT001 (drift) in output:\n%s", text)
	}
	if !strings.Contains(text, "DRIFT002") {
		t.Errorf("expected DRIFT002 (missing) in output:\n%s", text)
	}
	if strings.Contains(text, "DRIFT003") {
		t.Errorf("did not expect DRIFT003 without --strict:\n%s", text)
	}
}

func TestRunStrictReportsOrphans(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--desired", "testdata/desired", "--live", "testdata/live", "--strict"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.Contains(out.String(), "DRIFT003") {
		t.Errorf("expected DRIFT003 with --strict:\n%s", out.String())
	}
}

func TestRunJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"--desired", "testdata/desired", "--live", "testdata/live", "--json"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(out.String()), "[") {
		t.Errorf("expected JSON array output, got:\n%s", out.String())
	}
}

func TestRunNoDriftExitsZero(t *testing.T) {
	dir := t.TempDir()
	var out, errBuf bytes.Buffer
	code := run([]string{"--desired", dir, "--live", dir}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0 for empty/matching dirs, got %d", code)
	}
}
