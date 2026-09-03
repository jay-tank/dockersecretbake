package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRun_UsageError(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRun_MissingDir(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "/no/such/dir"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRun_EmptyDirNoSourceFiles(t *testing.T) {
	dir := t.TempDir()
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", dir}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit 2 for a dir with no recognized source files, got %d", code)
	}
}

func TestRun_ZapBadReturnsBlockerExit(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/zap_bad"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d, stderr=%s", code, errBuf.String())
	}
	if !bytes.Contains(out.Bytes(), []byte("LS001")) {
		t.Errorf("expected LS001 in output, got: %s", out.String())
	}
}

func TestRun_ZapCleanReturnsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/zap_clean"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s stderr=%s", code, out.String(), errBuf.String())
	}
}

func TestRun_PythonBadReturnsZeroWithoutStrict(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/python_bad"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0 (warning-only), got %d", code)
	}
	if !bytes.Contains(out.Bytes(), []byte("LS002")) {
		t.Errorf("expected LS002 in output, got: %s", out.String())
	}
}

func TestRun_PythonBadStrictReturnsOne(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/python_bad", "--strict"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1 with --strict, got %d", code)
	}
}

func TestRun_PythonCleanReturnsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/python_clean", "--strict"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s", code, out.String())
	}
}

func TestRun_OtelBadReturnsZeroWithoutStrict(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/otel_bad"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0 (warning-only), got %d", code)
	}
	if !bytes.Contains(out.Bytes(), []byte("LS002")) {
		t.Errorf("expected LS002 in output, got: %s", out.String())
	}
}

func TestRun_CleanDirReturnsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/clean"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !bytes.Contains(out.Bytes(), []byte("no log-sampling gaps found")) {
		t.Errorf("expected clean message, got: %s", out.String())
	}
}

func TestRun_JSONOutputIsValidAndFlagsBlocker(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/zap_bad", "--json"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !bytes.Contains(out.Bytes(), []byte(`"rule": "LS001"`)) {
		t.Errorf("expected JSON to contain rule LS001, got: %s", out.String())
	}
}

func TestRun_UnknownFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"scan", "testdata/src/clean", "--bogus"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("expected exit 2 for unknown flag, got %d", code)
	}
}

// --- true black-box integration test: build the real binary and exec it ---

func TestIntegration_RealBinaryAgainstFixtures(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary build in -short mode")
	}

	dir := t.TempDir()
	binPath := filepath.Join(dir, "logsamplinggap")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantSub  string
	}{
		{"zap-blocker", []string{"scan", "testdata/src/zap_bad"}, 1, "LS001"},
		{"zap-clean", []string{"scan", "testdata/src/zap_clean"}, 0, "no log-sampling gaps"},
		{"python-warning-lenient", []string{"scan", "testdata/src/python_bad"}, 0, "LS002"},
		{"python-warning-strict", []string{"scan", "testdata/src/python_bad", "--strict"}, 1, "LS002"},
		{"python-clean", []string{"scan", "testdata/src/python_clean"}, 0, "no log-sampling gaps"},
		{"otel-warning", []string{"scan", "testdata/src/otel_bad"}, 0, "LS002"},
		{"clean-dir", []string{"scan", "testdata/src/clean"}, 0, "no log-sampling gaps"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(binPath, tc.args...)
			var out bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &out
			err := cmd.Run()

			gotCode := 0
			if exitErr, ok := err.(*exec.ExitError); ok {
				gotCode = exitErr.ExitCode()
			} else if err != nil {
				t.Fatalf("unexpected exec error: %v", err)
			}

			if gotCode != tc.wantCode {
				t.Errorf("exit code = %d, want %d; output:\n%s", gotCode, tc.wantCode, out.String())
			}
			if !bytes.Contains(out.Bytes(), []byte(tc.wantSub)) {
				t.Errorf("expected output to contain %q; got:\n%s", tc.wantSub, out.String())
			}
		})
	}
}
