package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeWriter is a minimal io.Writer used to capture CLI output in tests.
type fakeWriter struct {
	bytes.Buffer
}

func containsSubstring(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}

func TestRunUsageError(t *testing.T) {
	var stdout, stderr fakeWriter
	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2 for no args, got %d", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Errorf("expected usage message, got %s", stderr.String())
	}
}

func TestRunUnknownFlag(t *testing.T) {
	var stdout, stderr fakeWriter
	code := run([]string{"scan", "testdata/clean.bash_history", "--bogus"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2 for unknown flag, got %d", code)
	}
}

func TestRunMissingFile(t *testing.T) {
	var stdout, stderr fakeWriter
	code := run([]string{"scan", "/path/does/not/exist/shellhistleak-test"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2 for missing file, got %d", code)
	}
}

func TestRunCleanFixtureExitsZero(t *testing.T) {
	var stdout, stderr fakeWriter
	code := run([]string{"scan", "testdata/clean.bash_history"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0 for clean fixture, got %d; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "no issues found") {
		t.Errorf("expected clean message, got %s", stdout.String())
	}
}

func TestRunMixedFixtureExitsOne(t *testing.T) {
	var stdout, stderr fakeWriter
	code := run([]string{"scan", "testdata/bash_mixed.bash_history"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1 for mixed fixture with SH001, got %d; stdout=%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "SH001") {
		t.Errorf("expected SH001 in output, got %s", stdout.String())
	}
}

func TestRunInvalidFormatFlag(t *testing.T) {
	var stdout, stderr fakeWriter
	code := run([]string{"scan", "testdata/clean.bash_history", "--format=powershell"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2 for bad --format value, got %d", code)
	}
}

func TestRunNoFilesAndNoDefaultsFound(t *testing.T) {
	// Point HOME at an empty temp dir so none of the default history file
	// paths exist, and confirm the CLI reports a clean usage error (exit 2)
	// rather than crashing.
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	defer os.Setenv("HOME", oldHome)

	var stdout, stderr fakeWriter
	code := run([]string{"scan"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2 when no default history files exist, got %d; stderr=%s", code, stderr.String())
	}
}

func TestRunDefaultDiscoversHistoryFile(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	defer os.Setenv("HOME", oldHome)

	content, err := os.ReadFile("testdata/bash_mixed.bash_history")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".bash_history"), content, 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr fakeWriter
	code := run([]string{"scan"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1 discovering default ~/.bash_history with blockers, got %d; stderr=%s", code, stderr.String())
	}
}
