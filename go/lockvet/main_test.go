package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRunBadSubcommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"bogus", "testdata/s3_no_lock"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRunDirNotFound(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRunNotADirectory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/s3_no_lock/main.tf"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRunTL001Blocker(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/s3_no_lock"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d, stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "TL001") {
		t.Errorf("expected TL001 in output, got %s", stdout.String())
	}
}

func TestRunS3DynamoDBClean(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/s3_dynamodb"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRunS3UseLockfileClean(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/s3_use_lockfile"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRunGCSNeverFlagged(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/gcs_clean"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 for gcs, got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRunAzurermNeverFlagged(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/azurerm_clean"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 for azurerm, got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRunConsulLockFalseBlocker(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/consul_lockfalse"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.Contains(stdout.String(), "TL001") {
		t.Errorf("expected TL001 in output, got %s", stdout.String())
	}
}

func TestRunConsulDefaultClean(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/consul_default"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRunLocalBackendWarnDoesNotFail(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/local_backend"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 (warning only), got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "TL002") {
		t.Errorf("expected TL002 in output, got %s", stdout.String())
	}
}

func TestRunNoBackendIsClean(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/no_backend"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 (no backend declared is informational, not an error), got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRunJSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/s3_no_lock", "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	var findings []Finding
	if err := json.Unmarshal(stdout.Bytes(), &findings); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, stdout.String())
	}
	if len(findings) != 1 || findings[0].Code != "TL001" {
		t.Errorf("unexpected findings: %+v", findings)
	}
}
