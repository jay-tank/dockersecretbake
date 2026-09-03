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

func TestRunDirNotFound(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/does-not-exist"}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("expected exit 2, got %d", code)
	}
}

func TestRunDI001Blocker(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/di001"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d, stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "DI001") {
		t.Errorf("expected DI001 in output, got %s", stdout.String())
	}
}

func TestRunCleanWhenIndexAddedInLaterMigration(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/clean_later_index"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRunDI002WarningDoesNotFailByDefault(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/di002"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 (warning only, no --strict), got %d", code)
	}
	if !strings.Contains(stdout.String(), "DI002") {
		t.Errorf("expected DI002 in output, got %s", stdout.String())
	}
}

func TestRunDI002FailsWithStrict(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/di002", "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1 with --strict, got %d", code)
	}
}

func TestRunCleanPKAndUniqueNotFlagged(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/clean_pk_unique"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d, stdout=%s", code, stdout.String())
	}
}

func TestRunJSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/di001", "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	var findings []Finding
	if err := json.Unmarshal(stdout.Bytes(), &findings); err != nil {
		t.Fatalf("expected valid JSON, got error %v, output: %s", err, stdout.String())
	}
	if len(findings) != 1 || findings[0].Code != "DI001" {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestRunSingleFileArgument(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"scan", "testdata/di001/002_orders.sql"}, &stdout, &stderr)
	// Scanning only the second file in isolation still finds the FK, and
	// since the referenced-table's migration isn't included there is still
	// no index for it anywhere in the (smaller) scanned set.
	if code != 1 {
		t.Fatalf("expected exit 1, got %d, stderr=%s", code, stderr.String())
	}
}
