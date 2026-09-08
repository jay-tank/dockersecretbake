package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestScanTree_BadGithubActionsFixture(t *testing.T) {
	findings, err := ScanTree("testdata/bad-ghactions")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) == 0 {
		t.Fatalf("expected findings, got none")
	}
	found := false
	for _, f := range findings {
		if f.Code == "SV001" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected an SV001 finding, got: %+v", findings)
	}
}

func TestScanTree_CleanGithubActionsFixture(t *testing.T) {
	findings, err := ScanTree("testdata/clean-ghactions")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings on a workflow with cosign verify, got: %+v", findings)
	}
}

func TestScanTree_BadGitlabFixture(t *testing.T) {
	findings, err := ScanTree("testdata/bad-gitlab")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	found := false
	for _, f := range findings {
		if f.Code == "SV001" && f.File == ".gitlab-ci.yml" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected SV001 on .gitlab-ci.yml, got: %+v", findings)
	}
}

func TestScanTree_BadK8sFixtureWarnsNoPolicy(t *testing.T) {
	findings, err := ScanTree("testdata/bad-k8s")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "SV002" || findings[0].Severity != Warning {
		t.Fatalf("expected exactly one SV002 warning, got: %+v", findings)
	}
}

func TestScanTree_CleanK8sFixtureWithPolicyIsClean(t *testing.T) {
	findings, err := ScanTree("testdata/clean-k8s")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings when a ClusterImagePolicy is present, got: %+v", findings)
	}
}

func TestScanTree_IgnoreTreeIsClean(t *testing.T) {
	findings, err := ScanTree("testdata/ignore-tree")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected .sigverifygapignore and inline markers to suppress all findings, got: %+v", findings)
	}
}

func TestRun_ExitCodesForBlockerAndClean(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/bad-ghactions"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1 for SV001 finding, got %d (stderr=%s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SV001") {
		t.Fatalf("expected SV001 in output, got: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"check", "testdata/clean-ghactions"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 for clean workflow, got %d", code)
	}
}

func TestRun_SV002WarningOnlyExitsZeroWithoutStrict(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/bad-k8s"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 for warning-only findings without --strict, got %d", code)
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"check", "testdata/bad-k8s", "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1 for warning-only findings with --strict, got %d", code)
	}
}

func TestRun_JSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/bad-ghactions", "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.HasPrefix(strings.TrimSpace(stdout.String()), "[") {
		t.Fatalf("expected JSON array output, got: %s", stdout.String())
	}
}

func TestRun_UsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"bogus"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2 for usage error, got %d", code)
	}
}

func TestRun_MissingDirectory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2 for missing directory, got %d", code)
	}
}
