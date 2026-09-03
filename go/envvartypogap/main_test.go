package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildBinary compiles the real CLI binary once for integration tests and
// returns its path.
func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "envvartypogap")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func runBinary(t *testing.T, bin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code = 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("failed to run binary: %v", err)
		}
	}
	return outBuf.String(), errBuf.String(), code
}

func TestIntegrationEV001Blocker(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, code := runBinary(t, bin, "scan", "testdata/ev001")
	if code != 1 {
		t.Fatalf("expected exit 1 (blocker) for ev001 fixture, got %d\nstdout: %s", code, stdout)
	}
	for _, want := range []string{"EV001", "JWT_SECRET", "JWT_SECERT"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected stdout to contain %q, got:\n%s", want, stdout)
		}
	}
}

func TestIntegrationEV002Warning(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, code := runBinary(t, bin, "scan", "testdata/ev002")
	if code != 0 {
		t.Fatalf("expected exit 0 (warning only, non-strict) for ev002 fixture, got %d\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "EV002") {
		t.Errorf("expected stdout to contain EV002, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "[EV001]") {
		t.Errorf("did not expect an EV001 finding in ev002 fixture output, got:\n%s", stdout)
	}
}

func TestIntegrationEV002StrictFails(t *testing.T) {
	bin := buildBinary(t)
	_, _, code := runBinary(t, bin, "scan", "testdata/ev002", "--strict")
	if code != 1 {
		t.Fatalf("expected exit 1 under --strict for ev002 fixture, got %d", code)
	}
}

func TestIntegrationCleanCodebase(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, code := runBinary(t, bin, "scan", "testdata/clean")
	if code != 0 {
		t.Fatalf("expected exit 0 for clean fixture, got %d\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "no near-miss") {
		t.Errorf("expected clean message, got:\n%s", stdout)
	}
}

func TestIntegrationMixedLanguages(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, code := runBinary(t, bin, "scan", "testdata/mixed", "--json")
	if code != 1 {
		t.Fatalf("expected exit 1 (blocker) for mixed fixture, got %d\nstdout: %s", code, stdout)
	}
	for _, want := range []string{"EV001", "ENCRYPTION_KEY", "ENCRYTION_KEY"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected JSON output to contain %q, got:\n%s", want, stdout)
		}
	}
}

func TestIntegrationJSONFlagIsValidShape(t *testing.T) {
	bin := buildBinary(t)
	stdout, _, _ := runBinary(t, bin, "scan", "testdata/ev001", "--json")
	trimmed := strings.TrimSpace(stdout)
	if !strings.HasPrefix(trimmed, "[") || !strings.HasSuffix(trimmed, "]") {
		t.Errorf("expected JSON array output, got:\n%s", stdout)
	}
}

func TestIntegrationMissingDirIsUsageError(t *testing.T) {
	bin := buildBinary(t)
	_, stderr, code := runBinary(t, bin, "scan", "testdata/does-not-exist")
	if code != 2 {
		t.Fatalf("expected exit 2 for missing directory, got %d", code)
	}
	if stderr == "" {
		t.Error("expected an error message on stderr")
	}
}

func TestIntegrationNoArgsIsUsageError(t *testing.T) {
	bin := buildBinary(t)
	_, _, code := runBinary(t, bin)
	if code != 2 {
		t.Fatalf("expected exit 2 for no args, got %d", code)
	}
}

func TestIntegrationNoSourceFilesIsUsageError(t *testing.T) {
	bin := buildBinary(t)
	emptyDir := t.TempDir()
	_, stderr, code := runBinary(t, bin, "scan", emptyDir)
	if code != 2 {
		t.Fatalf("expected exit 2 for a directory with no recognized source files, got %d", code)
	}
	if !strings.Contains(stderr, "no recognized env var reads") {
		t.Errorf("expected explanatory stderr message, got %q", stderr)
	}
}
