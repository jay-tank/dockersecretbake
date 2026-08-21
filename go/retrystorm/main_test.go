package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Errorf("expected usage message, got %q", stderr.String())
	}
}

func TestRunBadCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"bogus", "a"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunMissingSourceDir(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "/no/such/dir"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunSourceDirIsFile(t *testing.T) {
	dir := t.TempDir()
	f := writeFile(t, dir, "x.go", "package main\n")
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", f}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunUnknownFlag(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir, "--bogus"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unknown flag") {
		t.Errorf("expected unknown flag message, got %q", stderr.String())
	}
}

func TestRunBlockerFindingsExitOne(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(func() error { return nil }, retry.Attempts(5))
}
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "RS001") {
		t.Errorf("expected RS001 in output, got %q", stdout.String())
	}
}

func TestRunJSONOutput(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(func() error { return nil }, retry.Attempts(5))
}
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir, "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Errorf("expected JSON array output, got %q", stdout.String())
	}
}

func TestRunCleanTreeExitsZero(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
		retry.Attempts(5),
	)
}
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "No unsafe retry configurations found.") {
		t.Errorf("got %q", stdout.String())
	}
}

func TestRunWarningOnlyExitsZeroWithoutStrict(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
		retry.Attempts(0),
	)
}
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0 (RS003 alone must not block); stdout=%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "RS003") {
		t.Errorf("expected RS003 warning in output, got %q", stdout.String())
	}
}

func TestRunWarningOnlyExitsOneWithStrict(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

import "github.com/avast/retry-go/v4"

func f() error {
	return retry.Do(
		func() error { return nil },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
		retry.Attempts(0),
	)
}
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir, "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1 (--strict must fail on warnings); stdout=%s", code, stdout.String())
	}
}

// TestBinaryIntegration builds the real retrystorm binary and runs it
// against the examples/ fixtures end-to-end, exercising the exact code path
// a user invokes from a shell.
func TestBinaryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary integration test in -short mode")
	}

	binDir := t.TempDir()
	binPath := filepath.Join(binDir, "retrystorm")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	buildCmd.Env = append(buildCmd.Environ(), "CGO_ENABLED=0")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	examplesDir, err := filepath.Abs("examples")
	if err != nil {
		t.Fatalf("resolving examples dir: %v", err)
	}

	t.Run("leaky", func(t *testing.T) {
		cmd := exec.Command(binPath, "scan", filepath.Join(examplesDir, "leaky"), "--json")
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()

		exitErr, ok := err.(*exec.ExitError)
		if err != nil && !ok {
			t.Fatalf("running binary: %v (stderr=%s)", err, stderr.String())
		}
		gotCode := 0
		if ok {
			gotCode = exitErr.ExitCode()
		}
		if gotCode != 1 {
			t.Fatalf("got exit code %d, want 1; stdout=%s stderr=%s", gotCode, stdout.String(), stderr.String())
		}

		out := stdout.String()
		for _, want := range []string{"RS001", "RS002", "RS003"} {
			if !strings.Contains(out, want) {
				t.Errorf("expected binary JSON output to contain %s, got:\n%s", want, out)
			}
		}
	})

	t.Run("clean", func(t *testing.T) {
		cmd := exec.Command(binPath, "scan", filepath.Join(examplesDir, "clean"))
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil {
			t.Fatalf("running binary against clean examples should exit 0: %v (stdout=%s stderr=%s)", err, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "No unsafe retry configurations found.") {
			t.Errorf("got %q", stdout.String())
		}
	})
}
