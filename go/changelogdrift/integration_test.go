package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// buildBinary compiles the real changelogdrift binary once for the whole
// integration test run and returns its path.
func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	binPath := filepath.Join(dir, "changelogdrift")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("building binary: %v\n%s", err, out)
	}
	return binPath
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}

// TestIntegration_NPMExample_CleanChangelogStillReportsDrift builds the real
// binary and runs it against the checked-in npm example fixture, whose
// package.json (1.3.0) is ahead of its CHANGELOG.md's newest heading
// (1.2.0), demonstrating the real CD001 blocker path end-to-end.
func TestIntegration_NPMExample_ReportsCD001(t *testing.T) {
	bin := buildBinary(t)
	exampleDir := filepath.Join(repoRoot(t), "examples", "npm-example")

	cmd := exec.Command(bin, "check", exampleDir)
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok && err != nil {
		t.Fatalf("running binary: %v\n%s", err, out)
	}
	code := 0
	if ok {
		code = exitErr.ExitCode()
	}
	if code != 1 {
		t.Fatalf("got exit %d, want 1 (CD001 blocker)\noutput:\n%s", code, out)
	}
	if !strings.Contains(string(out), "CD001") {
		t.Fatalf("expected CD001 in output, got:\n%s", out)
	}
	if !strings.Contains(string(out), "1.3.0") {
		t.Fatalf("expected the manifest version 1.3.0 in output, got:\n%s", out)
	}
}

// TestIntegration_PythonExample_Clean builds the real binary and runs it
// against the checked-in python example fixture, whose pyproject.toml
// version matches the changelog's top entry, demonstrating the clean exit-0
// path end-to-end.
func TestIntegration_PythonExample_Clean(t *testing.T) {
	bin := buildBinary(t)
	exampleDir := filepath.Join(repoRoot(t), "examples", "python-example")

	cmd := exec.Command(bin, "check", exampleDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected clean exit 0, got error %v\noutput:\n%s", err, out)
	}
	if !strings.Contains(string(out), "No changelog drift found") {
		t.Fatalf("expected clean message, got:\n%s", out)
	}
}

// TestIntegration_RustExample_ReportsCD001AndCD002 builds the real binary
// and runs it against the checked-in rust example fixture, whose Cargo.toml
// (2.1.0) has neither a matching heading nor an Unreleased section, and
// whose top-most entry (2.0.0) also doesn't match — triggering both CD001
// and CD002.
func TestIntegration_RustExample_ReportsCD001AndCD002(t *testing.T) {
	bin := buildBinary(t)
	exampleDir := filepath.Join(repoRoot(t), "examples", "rust-example")

	cmd := exec.Command(bin, "check", exampleDir, "--json")
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok && err != nil {
		t.Fatalf("running binary: %v\n%s", err, out)
	}
	code := 0
	if ok {
		code = exitErr.ExitCode()
	}
	if code != 1 {
		t.Fatalf("got exit %d, want 1", code)
	}
	if !strings.Contains(string(out), "CD001") || !strings.Contains(string(out), "CD002") {
		t.Fatalf("expected both CD001 and CD002 in JSON output, got:\n%s", out)
	}
}

// TestIntegration_NoChangelogFile builds the real binary and runs it against
// a directory with a manifest but no CHANGELOG.md at all, confirming the
// documented no-op exit-0 behavior end-to-end.
func TestIntegration_NoChangelogFile(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"version":"1.0.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin, "check", dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected exit 0, got error %v\noutput:\n%s", err, out)
	}
	if !strings.Contains(string(out), "No CHANGELOG.md found") {
		t.Fatalf("expected no-op message, got:\n%s", out)
	}
}

// TestIntegration_UsageError builds the real binary and confirms exit code 2
// on a directory with no supported manifest.
func TestIntegration_UsageError(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	cmd := exec.Command(bin, "check", dir)
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected exit error, got %v\noutput:\n%s", err, out)
	}
	if exitErr.ExitCode() != 2 {
		t.Fatalf("got exit %d, want 2", exitErr.ExitCode())
	}
}
