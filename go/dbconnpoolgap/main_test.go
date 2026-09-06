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
	code := run([]string{"scan", "testdata/src/go_bad.go"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunNoRecognizedSourceFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "README.md", "nothing here")
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("got exit code %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "no recognized source files") {
		t.Errorf("got %q", stderr.String())
	}
}

func TestRunBlockerFindings(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/src"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"DP001", "SetConnMaxLifetime", "pool_recycle", "maxLifetime", "maxLifetimeSeconds"} {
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

func TestRunCleanTree(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "clean.go", `package clean

import (
	"database/sql"
	"time"
)

func f() {
	db, _ := sql.Open("postgres", "dsn")
	db.SetConnMaxLifetime(30 * time.Minute)
	_ = db
}
`)

	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "No connection pool max-lifetime gaps found.") {
		t.Errorf("got %q", stdout.String())
	}
}

// TestBinaryIntegration builds the real dbconnpoolgap binary and runs it
// against the examples/ fixtures end-to-end, exercising the exact code path
// a user invokes from a shell, covering Go and Python DP001 cases plus
// clean Java and Node.js fixtures.
func TestBinaryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary integration test in -short mode")
	}

	binDir := t.TempDir()
	binPath := filepath.Join(binDir, "dbconnpoolgap")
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

	cmd := exec.Command(binPath, "scan", filepath.Join(examplesDir, "src"), "--json")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()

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
	for _, want := range []string{"DP001", "db.go", "app.py"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected binary JSON output to contain %s, got:\n%s", want, out)
		}
	}
	if strings.Contains(out, "PoolClean.java") || strings.Contains(out, "server.js") {
		t.Errorf("expected clean Java/Node fixtures to produce no findings, got:\n%s", out)
	}
}
