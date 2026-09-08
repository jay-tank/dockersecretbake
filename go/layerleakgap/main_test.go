package main

import (
	"bytes"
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
	code := run([]string{"scan", "testdata/dockerfiles/clean", "--bogus"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunMissingPath(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "does/not/exist"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("got exit code %d, want 2", code)
	}
}

func TestRunLL001Blocker(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/ll001-arg-run"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "LL001") {
		t.Errorf("expected LL001 in output, got %s", stdout.String())
	}
}

func TestRunLL002Blocker(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/ll002-env-secret"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "LL002") {
		t.Errorf("expected LL002 in output, got %s", stdout.String())
	}
}

func TestRunSafeMountNotFlagged(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/safe-mount"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0; stdout=%s", code, stdout.String())
	}
}

func TestRunCleanNoFindings(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/clean"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "No layer-leaking secrets found") {
		t.Errorf("expected clean message, got %s", stdout.String())
	}
}

func TestRunInlineIgnoreSuppresses(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/ignored"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0 (ignored); stdout=%s", code, stdout.String())
	}
}

func TestRunJSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/dockerfiles/ll001-arg-run", "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), `"code": "LL001"`) {
		t.Errorf("expected JSON with code LL001, got %s", stdout.String())
	}
}

func TestRunWorkflowLL004WarnOnly(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/workflows"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("got exit code %d, want 0 (warn-only without --strict); stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "LL004") {
		t.Errorf("expected LL004 in output, got %s", stdout.String())
	}
}

func TestRunWorkflowLL004StrictFails(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/workflows", "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("got exit code %d, want 1 with --strict", code)
	}
}
