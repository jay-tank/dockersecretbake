package main

// Integration tests that build the REAL shellhistleak binary and run it as
// a subprocess against the real fixture files in testdata/, exercising the
// full CLI end to end (flag parsing, exit codes, and both output formats).
//
// All secret-shaped values used in testdata/ are obviously-fake,
// non-functional placeholders (e.g. "sk-thisisatestkeynotreal1234567890");
// none are, or resemble, any real credential.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "shellhistleak")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func TestIntegration_BashMixedFixture(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "scan", "testdata/bash_mixed.bash_history")
	out, err := cmd.CombinedOutput()
	exitCode := cmd.ProcessState.ExitCode()
	_ = err
	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d; output=%s", exitCode, out)
	}
	if !strings.Contains(string(out), "SH001") {
		t.Errorf("expected SH001 in output, got %s", out)
	}
	if !strings.Contains(string(out), "SH002") {
		t.Errorf("expected SH002 in output, got %s", out)
	}
	if strings.Contains(string(out), "sk-thisisatestkeynotreal1234567890") {
		t.Fatalf("CLI output must never contain the full secret value:\n%s", out)
	}
}

func TestIntegration_ZshExtendedFixture(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "scan", "testdata/zsh_extended_mixed.zsh_history", "--json")
	out, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %d; output=%s", cmd.ProcessState.ExitCode(), out)
	}
	if !strings.Contains(string(out), `"rule": "SH001"`) {
		t.Errorf("expected SH001 in JSON output, got %s", out)
	}
	if strings.Contains(string(out), "notarealpassword987") {
		t.Fatalf("CLI JSON output must never contain the full secret value:\n%s", out)
	}
}

func TestIntegration_FishFixture(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "scan", "testdata/fish_history")
	out, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %d; output=%s", cmd.ProcessState.ExitCode(), out)
	}
	if strings.Contains(string(out), "sk-thisisatestkeynotreal1234567890") {
		t.Fatalf("CLI output must never contain the full secret value:\n%s", out)
	}
	if strings.Contains(string(out), "notarealtoken1234567890AB") {
		t.Fatalf("CLI output must never contain the full secret value:\n%s", out)
	}
}

func TestIntegration_CleanFixtureExitsZero(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "scan", "testdata/clean.bash_history")
	out, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 0 {
		t.Fatalf("expected exit code 0 for clean fixture, got %d; output=%s", cmd.ProcessState.ExitCode(), out)
	}
	if !strings.Contains(string(out), "no issues found") {
		t.Errorf("expected clean message, got %s", out)
	}
}

func TestIntegration_StrictFailsOnSH002Only(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	path := filepath.Join(dir, ".bash_history")
	if err := os.WriteFile(path, []byte("export API_TOKEN=notarealtoken98765\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Without --strict: SH002-only findings exit 0.
	cmd := exec.Command(bin, "scan", path)
	out, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 0 {
		t.Fatalf("expected exit 0 without --strict for SH002-only, got %d; output=%s", cmd.ProcessState.ExitCode(), out)
	}

	// With --strict: same input exits 1.
	cmd = exec.Command(bin, "scan", path, "--strict")
	out, _ = cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 1 {
		t.Fatalf("expected exit 1 with --strict for SH002-only, got %d; output=%s", cmd.ProcessState.ExitCode(), out)
	}
}

func TestIntegration_UsageErrorExitCode(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin)
	out, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != 2 {
		t.Fatalf("expected exit code 2 for no args, got %d; output=%s", cmd.ProcessState.ExitCode(), out)
	}
}
