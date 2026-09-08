package main

import "testing"

func TestCheckGoFile_HTTPHandlerNoSpan(t *testing.T) {
	findings, err := CheckGoFile("testdata/os001-http-handler.go", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS001" || findings[0].Severity != Blocker {
		t.Fatalf("expected 1 OS001 blocker, got %+v", findings)
	}
}

func TestCheckGoFile_HTTPHandlerWithSpan_Clean(t *testing.T) {
	findings, err := CheckGoFile("testdata/clean-http-handler.go", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckGoFile_GinHandlerNoSpan(t *testing.T) {
	findings, err := CheckGoFile("testdata/os001-gin-handler.go", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS001" {
		t.Fatalf("expected 1 OS001, got %+v", findings)
	}
}

func TestCheckGoFile_ConsumerWarning(t *testing.T) {
	findings, err := CheckGoFile("testdata/os002-consumer-warning.go", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS002" || findings[0].Severity != Warning {
		t.Fatalf("expected 1 OS002 warning, got %+v", findings)
	}
}

func TestCheckGoFile_NotAHandler_NoFindings(t *testing.T) {
	findings, err := CheckGoFile("testdata/not-a-handler.go", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings for a plain helper func, got %+v", findings)
	}
}

func TestCheckGoFile_InlineIgnore(t *testing.T) {
	findings, err := CheckGoFile("testdata/ignored-inline.go", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected inline-ignored handler to produce no findings, got %+v", findings)
	}
}

func TestCheckGoFile_IgnoreFileSuppression(t *testing.T) {
	ignores := IgnoreSet{"testdata/os001-http-handler.go:5": true}
	findings, err := CheckGoFile("testdata/os001-http-handler.go", ignores)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected .otelspangapignore entry to suppress finding, got %+v", findings)
	}
}
