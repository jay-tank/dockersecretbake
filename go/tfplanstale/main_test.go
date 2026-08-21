package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun_NoArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run(nil, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_UnknownSubcommand(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"bogus"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRunRecordAndCheck_FreshRoundTrip(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")

	var out, errOut bytes.Buffer
	code := run([]string{"record", "testdata/plan.json", "testdata/tfsrc", "--out", manifestPath}, &out, &errOut)
	if code != 0 {
		t.Fatalf("record failed: exit %d, stderr: %s", code, errOut.String())
	}
	if _, err := os.Stat(manifestPath); err != nil {
		t.Fatalf("expected manifest to be written: %v", err)
	}

	out.Reset()
	errOut.Reset()
	code = run([]string{"check", manifestPath, "testdata/tfsrc"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected fresh check to exit 0, got %d, stdout: %s stderr: %s", code, out.String(), errOut.String())
	}
}

func TestRunRecordAndCheck_StaleRoundTrip(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")

	var out, errOut bytes.Buffer
	code := run([]string{"record", "testdata/plan.json", "testdata/tfsrc", "--out", manifestPath}, &out, &errOut)
	if code != 0 {
		t.Fatalf("record failed: exit %d, stderr: %s", code, errOut.String())
	}

	out.Reset()
	errOut.Reset()
	code = run([]string{"check", manifestPath, "testdata/tfsrc_edited", "--json"}, &out, &errOut)
	if code != 1 {
		t.Fatalf("expected stale check to exit 1, got %d, stdout: %s stderr: %s", code, out.String(), errOut.String())
	}
	if !bytes.Contains(out.Bytes(), []byte("TP001")) {
		t.Fatalf("expected TP001 in JSON output, got: %s", out.String())
	}
}

func TestRunCheck_MissingManifest(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist.json", "testdata/tfsrc"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2 for missing manifest, got %d", code)
	}
}

func TestRunCheck_MissingTFDir(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "manifest.json")
	var out, errOut bytes.Buffer
	run([]string{"record", "testdata/plan.json", "testdata/tfsrc", "--out", manifestPath}, &out, &errOut)

	out.Reset()
	errOut.Reset()
	code := run([]string{"check", manifestPath, "testdata/does-not-exist-dir"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2 for missing tf dir, got %d", code)
	}
}

func TestRunRecord_BadPlanJSON(t *testing.T) {
	dir := t.TempDir()
	badPlan := filepath.Join(dir, "plan.json")
	os.WriteFile(badPlan, []byte("not json"), 0o644)
	manifestPath := filepath.Join(dir, "manifest.json")

	var out, errOut bytes.Buffer
	code := run([]string{"record", badPlan, "testdata/tfsrc", "--out", manifestPath}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2 for bad plan JSON, got %d", code)
	}
}

func TestRunRecord_MissingOutFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"record", "testdata/plan.json", "testdata/tfsrc"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("expected exit 2 when --out is missing, got %d", code)
	}
}
