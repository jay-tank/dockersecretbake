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

func TestRunUnknownFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/db001-env-secret", "--bogus"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunMissingPath(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "/no/such/path"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

// TestRunDB001Blocker exercises the real DB001 fixture (baked ENV secret):
// expects exit 1, text output containing DB001.
func TestRunDB001Blocker(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/db001-env-secret"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "DB001") {
		t.Errorf("expected DB001 in output, got:\n%s", stdout.String())
	}
	if strings.Contains(stdout.String(), "DB002") {
		t.Errorf("did not expect DB002 in this fixture's output, got:\n%s", stdout.String())
	}
}

// TestRunDB002WarningOnlyExitsZeroWithoutStrict exercises the real DB002
// fixture (ARG with secret-shaped default): expects exit 0 by default
// (warning alone does not block), and exit 1 with --strict.
func TestRunDB002WarningOnlyExitsZeroWithoutStrict(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/db002-arg-default"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "DB002") {
		t.Errorf("expected DB002 in output, got:\n%s", stdout.String())
	}
}

func TestRunDB002WithStrictExitsOne(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/db002-arg-default", "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1 with --strict; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

// TestRunCleanMultistage exercises a genuinely clean multi-stage Dockerfile
// using bare (no-default) ARGs and non-secret ENVs only: expects exit 0 and
// no findings at all.
func TestRunCleanMultistage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/clean-multistage"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "No secret-shaped ENV/ARG instructions found.") {
		t.Errorf("expected clean message, got:\n%s", stdout.String())
	}
}

// TestRunLegitNonSecret exercises legitimate ENV/ARG usage that superficially
// resembles the secret markers (AUTH_MODE, AUTHOR_NAME, API_KEY_HEADER_NAME)
// or uses placeholder/reference values (SECRET_TOKEN=changeme,
// UPSTREAM_TOKEN=${CI_TOKEN}) and confirms it is NOT flagged, except for the
// documented AUTH-substring false positive on AUTHOR_NAME.
func TestRunLegitNonSecret(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/legit-non-secret", "--json"}, &stdout, &stderr)
	// AUTHOR_NAME still trips the AUTH substring heuristic (documented
	// false positive), and API_KEY_HEADER_NAME trips API_KEY, so this
	// fixture is not fully clean — but SECRET_TOKEN=changeme and
	// UPSTREAM_TOKEN=${CI_TOKEN} must NOT appear as findings.
	if code != 1 {
		t.Fatalf("got exit code %d, want 1 (documented AUTH/API_KEY substring false positives); stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	out := stdout.String()
	if strings.Contains(out, `"key": "SECRET_TOKEN"`) {
		t.Errorf("SECRET_TOKEN=changeme should not be flagged (placeholder value), got:\n%s", out)
	}
	if strings.Contains(out, `"key": "UPSTREAM_TOKEN"`) {
		t.Errorf("UPSTREAM_TOKEN=${CI_TOKEN} should not be flagged (build-time reference), got:\n%s", out)
	}
}

func TestRunJSONOutputIsArray(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/db001-env-secret", "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Errorf("expected JSON array output, got %q", stdout.String())
	}
}

// TestBinaryIntegration builds the real dockersecretbake binary and runs it
// against the examples/ fixtures end-to-end, exercising the exact code path
// a user invokes from a shell.
func TestBinaryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary integration test in -short mode")
	}

	binDir := t.TempDir()
	binPath := filepath.Join(binDir, "dockersecretbake")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	buildCmd.Env = append(buildCmd.Environ(), "CGO_ENABLED=0")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	examplesDir, err := filepath.Abs("examples/dockerfiles")
	if err != nil {
		t.Fatalf("resolving examples dir: %v", err)
	}

	cmd := exec.Command(binPath, "scan", examplesDir, "--json")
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
	for _, want := range []string{"DB001", "DB002"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected binary JSON output to contain %s, got:\n%s", want, out)
		}
	}
}
