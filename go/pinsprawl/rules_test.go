package main

import "testing"

func hasRule(findings []Finding, rule string) bool {
	for _, f := range findings {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

func TestCheck_Conflict(t *testing.T) {
	res, err := ScanDir("testdata/conflict")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	findings := Check(res)
	if !hasRule(findings, "PS001") {
		t.Fatalf("expected PS001 finding, got %+v", findings)
	}
	if !hasRule(findings, "PS003") {
		t.Fatalf("expected PS003 finding, got %+v", findings)
	}

	blockerFound := false
	for _, f := range findings {
		if f.Rule == "PS001" && f.Severity != Blocker {
			t.Fatalf("PS001 should be a blocker, got %s", f.Severity)
		}
		if f.Rule == "PS001" {
			blockerFound = true
		}
	}
	if !blockerFound {
		t.Fatal("expected at least one PS001 finding")
	}
}

func TestCheck_Clean(t *testing.T) {
	res, err := ScanDir("testdata/clean")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	findings := Check(res)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheck_Unpinned(t *testing.T) {
	res, err := ScanDir("testdata/unpinned")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	findings := Check(res)
	if !hasRule(findings, "PS002") {
		t.Fatalf("expected PS002 finding, got %+v", findings)
	}
	for _, f := range findings {
		if f.Rule == "PS002" && f.Severity != Warn {
			t.Fatalf("PS002 should be a warning, got %s", f.Severity)
		}
	}
}
