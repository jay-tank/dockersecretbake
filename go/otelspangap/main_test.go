package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRun_UsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_MissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist.go"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_OS001ExitsOne(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/os001-http-handler.go"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d (stdout=%s stderr=%s)", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "OS001") {
		t.Errorf("expected OS001 in output: %s", stdout.String())
	}
}

func TestRun_CleanExitsZero(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/clean-http-handler.go"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stdout=%s stderr=%s)", code, stdout.String(), stderr.String())
	}
}

func TestRun_OS002WarningExitsZeroWithoutStrict(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/os002-consumer-warning.go"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 (warning-only), got %d", code)
	}
	if !strings.Contains(stdout.String(), "OS002") {
		t.Errorf("expected OS002 in output: %s", stdout.String())
	}
}

func TestRun_OS002ExitsOneWithStrict(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/os002-consumer-warning.go", "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1 with --strict, got %d", code)
	}
}

func TestRun_JSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/os001-http-handler.go", "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Errorf("expected JSON array output, got: %s", stdout.String())
	}
}

func TestRun_DirectoryTarget(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata"}, &stdout, &stderr)
	// testdata as a whole contains OS001 blocker fixtures, so this must fail.
	if code != 1 {
		t.Fatalf("expected exit 1 scanning the whole testdata dir, got %d (stderr=%s)", code, stderr.String())
	}
}

func TestRun_PythonAndNodeFixtures(t *testing.T) {
	cases := []struct {
		path     string
		wantCode int
	}{
		{"testdata/os001-view.py", 1},
		{"testdata/clean-view.py", 0},
		{"testdata/os001-fastapi.py", 1},
		{"testdata/os001-django-view.py", 1},
		{"testdata/os001-express.js", 1},
		{"testdata/clean-express.js", 0},
		{"testdata/os001-fastify.ts", 1},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{"check", tc.path}, &stdout, &stderr)
			if code != tc.wantCode {
				t.Fatalf("expected exit %d, got %d (stdout=%s stderr=%s)", tc.wantCode, code, stdout.String(), stderr.String())
			}
		})
	}
}

// TestIntegration_RealBinary builds the actual otelspangap binary and runs
// it as a subprocess against the real fixtures, exercising the full CLI
// path (argument parsing, process exit codes, real stdout) rather than
// calling run() in-process.
func TestIntegration_RealBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}

	dir := t.TempDir()
	binPath := filepath.Join(dir, "otelspangap")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Env = append(build.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building binary: %v\n%s", err, out)
	}

	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantSub  string
	}{
		{"os001-go", []string{"check", "testdata/os001-http-handler.go"}, 1, "OS001"},
		{"clean-go", []string{"check", "testdata/clean-http-handler.go"}, 0, "No uninstrumented entrypoints found."},
		{"os002-warn", []string{"check", "testdata/os002-consumer-warning.go"}, 0, "OS002"},
		{"os002-strict", []string{"check", "testdata/os002-consumer-warning.go", "--strict"}, 1, "OS002"},
		{"os001-py", []string{"check", "testdata/os001-view.py"}, 1, "OS001"},
		{"os001-js", []string{"check", "testdata/os001-express.js"}, 1, "OS001"},
		{"json", []string{"check", "testdata/os001-http-handler.go", "--json"}, 1, `"code": "OS001"`},
		{"usage", []string{}, 2, "usage:"},
		{"missing", []string{"check", "nope.go"}, 2, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binPath, tc.args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()

			gotCode := 0
			if exitErr, ok := err.(*exec.ExitError); ok {
				gotCode = exitErr.ExitCode()
			} else if err != nil {
				t.Fatalf("running binary: %v", err)
			}

			if gotCode != tc.wantCode {
				t.Fatalf("exit code = %d, want %d (stdout=%s stderr=%s)", gotCode, tc.wantCode, stdout.String(), stderr.String())
			}
			combined := stdout.String() + stderr.String()
			if tc.wantSub != "" && !strings.Contains(combined, tc.wantSub) {
				t.Errorf("expected output to contain %q, got: %s", tc.wantSub, combined)
			}
		})
	}
}
