package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRun_UsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{}, &out, &errOut)
	if code != 2 {
		t.Errorf("expected exit code 2, got %d", code)
	}
}

func TestRun_MissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist.yaml"}, &out, &errOut)
	if code != 2 {
		t.Errorf("expected exit code 2 for missing file, got %d", code)
	}
}

func TestRun_InvalidYAML(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/invalid.yaml"}, &out, &errOut)
	if code != 2 {
		t.Errorf("expected exit code 2 for invalid YAML, got %d", code)
	}
}

func TestRun_NoWebhooksIsCleanNotError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/no-webhooks.yaml"}, &out, &errOut)
	if code != 0 {
		t.Errorf("expected exit code 0 (no webhook configs = clean, not an error), got %d", code)
	}
}

func TestRun_BlockerExitsOne(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/gatekeeper-ignore.yaml"}, &out, &errOut)
	if code != 1 {
		t.Errorf("expected exit code 1 for AW001 blocker, got %d", code)
	}
	if !strings.Contains(out.String(), "AW001") {
		t.Errorf("expected output to mention AW001, got: %s", out.String())
	}
}

func TestRun_CleanExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/gatekeeper-fail.yaml"}, &out, &errOut)
	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}
}

func TestRun_WarningAloneExitsZeroWithoutStrict(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/sidecar-injector-ignore.yaml"}, &out, &errOut)
	if code != 0 {
		t.Errorf("expected exit code 0 for AW002-only without --strict, got %d", code)
	}
}

func TestRun_WarningWithStrictExitsOne(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/sidecar-injector-ignore.yaml", "--strict"}, &out, &errOut)
	if code != 1 {
		t.Errorf("expected exit code 1 for AW002 under --strict, got %d", code)
	}
}

func TestRun_JSONOutput(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"check", "testdata/gatekeeper-ignore.yaml", "--json"}, &out, &errOut)
	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(out.String(), `"code": "AW001"`) {
		t.Errorf("expected JSON output to contain AW001, got: %s", out.String())
	}
}

func TestRun_DirectoryInput(t *testing.T) {
	dir := t.TempDir()
	src := readTestdata(t, "kyverno-explicit-ignore.yaml")
	if err := os.WriteFile(filepath.Join(dir, "webhook.yaml"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"check", dir}, &out, &errOut)
	if code != 1 {
		t.Errorf("expected exit code 1 for a directory containing an AW001 fixture, got %d", code)
	}
}

// TestIntegration_BuildAndRunBinary builds the real binary and runs it
// against each fixture scenario as an external process, verifying the exit
// code convention end-to-end rather than only through the in-process run()
// helper used by the tests above.
func TestIntegration_BuildAndRunBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	binName := "admissionwebhookfailgap-integration-test-bin"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath, err := filepath.Abs(binName)
	if err != nil {
		t.Fatal(err)
	}

	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building binary: %v\n%s", err, out)
	}
	defer os.Remove(binPath)

	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
	}{
		{"gatekeeper ignore is AW001 blocker", []string{"check", "testdata/gatekeeper-ignore.yaml"}, 1, "AW001"},
		{"gatekeeper fail is clean", []string{"check", "testdata/gatekeeper-fail.yaml"}, 0, "No admission webhook"},
		{"sidecar injector ignore is AW002 warning, exit 0", []string{"check", "testdata/sidecar-injector-ignore.yaml"}, 0, "AW002"},
		{"clean multi-webhook manifest", []string{"check", "testdata/clean-multi.yaml"}, 0, "No admission webhook"},
		{"kyverno explicit ignore is AW001", []string{"check", "testdata/kyverno-explicit-ignore.yaml"}, 1, "AW001"},
		{"no webhooks is clean, not an error", []string{"check", "testdata/no-webhooks.yaml"}, 0, "No admission webhook"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(binPath, c.args...)
			var out bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &out
			err := cmd.Run()

			gotCode := 0
			if exitErr, ok := err.(*exec.ExitError); ok {
				gotCode = exitErr.ExitCode()
			} else if err != nil {
				t.Fatalf("running binary: %v", err)
			}

			if gotCode != c.wantCode {
				t.Errorf("exit code = %d, want %d (output: %s)", gotCode, c.wantCode, out.String())
			}
			if !strings.Contains(out.String(), c.wantOut) {
				t.Errorf("output does not contain %q: %s", c.wantOut, out.String())
			}
		})
	}
}
