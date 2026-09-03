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
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/src/auth.js"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunBlockerFindings(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/src"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"RL001", "RL002"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected output to contain %s, got:\n%s", want, out)
		}
	}
}

func TestRunJSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/src", "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Errorf("expected JSON array output, got %q", stdout.String())
	}
}

func TestRunCleanTreeNoSensitiveRoutes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
app.get('/dashboard', (req, res) => res.send('ok'));
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "No sensitive routes found") {
		t.Errorf("got %q", stdout.String())
	}
}

func TestRunCleanTreeAllProtected(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
const rateLimit = require('express-rate-limit');
const loginLimiter = rateLimit({ windowMs: 900000, max: 5 });
app.post('/login', loginLimiter, (req, res) => res.send('ok'));
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stdout=%s", code, stdout.String())
	}
}

func TestRunWarningOnlyExitsZeroWithoutStrict(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
app.post('/signup', (req, res) => res.send('ok'));
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0 (RL002 alone must not block); stdout=%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "RL002") {
		t.Errorf("expected RL002 warning in output, got %q", stdout.String())
	}
}

func TestRunStrictFailsOnWarningOnly(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", `
app.post('/signup', (req, res) => res.send('ok'));
`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir, "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1 under --strict; stdout=%s", code, stdout.String())
	}
}

// TestBinaryIntegration builds the real ratelimitgap binary and runs it
// against the examples/ fixtures end-to-end, exercising the exact code path
// a user invokes from a shell, across two frameworks (Express and Flask).
func TestBinaryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary integration test in -short mode")
	}

	binDir := t.TempDir()
	binPath := filepath.Join(binDir, "ratelimitgap")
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

	cases := []struct {
		name     string
		dir      string
		wantCode int
		wantOut  string
	}{
		{"express-vuln", "express-vuln", 1, "RL001"},
		{"express-clean", "express-clean", 0, "No findings"},
		{"flask-vuln", "flask-vuln", 1, "RL001"},
		{"flask-clean", "flask-clean", 0, "No findings"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(binPath, "scan", filepath.Join(examplesDir, c.dir))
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
			if gotCode != c.wantCode {
				t.Fatalf("got exit code %d, want %d; stdout=%s stderr=%s", gotCode, c.wantCode, stdout.String(), stderr.String())
			}
			if !strings.Contains(stdout.String(), c.wantOut) {
				t.Errorf("expected output to contain %q, got:\n%s", c.wantOut, stdout.String())
			}
		})
	}
}
