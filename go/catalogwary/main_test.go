package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun_ExitCodes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "catalog-info.yaml"), `
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: x
spec:
  type: service
  lifecycle: production
  owner: TODO
`)
	var out, errOut bytes.Buffer
	code := run([]string{"check", dir}, &out, &errOut)
	if code != 1 {
		t.Errorf("exit code = %d, want 1 (blocker present)", code)
	}
}

func TestRun_WarnOnlyNoStrict(t *testing.T) {
	dir := t.TempDir()
	svc := filepath.Join(dir, "svc")
	writeFile(t, filepath.Join(svc, "Dockerfile"), "FROM alpine\n")
	writeFile(t, filepath.Join(svc, "go.mod"), "module x\n\ngo 1.23\n")

	var out, errOut bytes.Buffer
	code := run([]string{"check", dir}, &out, &errOut)
	if code != 0 {
		t.Errorf("exit code = %d, want 0 (warnings only, no --strict)", code)
	}
}

func TestRun_WarnOnlyStrict(t *testing.T) {
	dir := t.TempDir()
	svc := filepath.Join(dir, "svc")
	writeFile(t, filepath.Join(svc, "Dockerfile"), "FROM alpine\n")
	writeFile(t, filepath.Join(svc, "go.mod"), "module x\n\ngo 1.23\n")

	var out, errOut bytes.Buffer
	code := run([]string{"check", dir, "--strict"}, &out, &errOut)
	if code != 1 {
		t.Errorf("exit code = %d, want 1 (--strict escalates warnings)", code)
	}
}

func TestRun_JSONOutput(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	code := run([]string{"check", dir, "--json"}, &out, &errOut)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if out.Len() == 0 {
		t.Error("expected JSON output")
	}
}

func TestRun_BadUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{}, &out, &errOut)
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

func TestRun_ExamplesFixtures(t *testing.T) {
	// Sanity: examples/missing-owner must produce a blocker, examples/well-formed must not.
	if _, err := os.Stat("examples/missing-owner/catalog-info.yaml"); err != nil {
		t.Skip("examples not present")
	}
	var out, errOut bytes.Buffer
	code := run([]string{"check", "examples/missing-owner"}, &out, &errOut)
	if code != 1 {
		t.Errorf("missing-owner: exit code = %d, want 1", code)
	}

	out.Reset()
	errOut.Reset()
	code = run([]string{"check", "examples/well-formed"}, &out, &errOut)
	if code != 0 {
		t.Errorf("well-formed: exit code = %d, want 0", code)
	}

	out.Reset()
	errOut.Reset()
	code = run([]string{"check", "examples/orphan-service", "--strict"}, &out, &errOut)
	if code != 1 {
		t.Errorf("orphan-service --strict: exit code = %d, want 1", code)
	}
}
