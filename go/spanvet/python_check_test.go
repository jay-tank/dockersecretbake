package main

import "testing"

func TestCheckPythonFile_FlaskViewNoSpan(t *testing.T) {
	findings, err := CheckPythonFile("testdata/os001-view.py", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS001" || findings[0].Severity != Blocker {
		t.Fatalf("expected 1 OS001 blocker, got %+v", findings)
	}
}

func TestCheckPythonFile_FlaskViewWithSpan_Clean(t *testing.T) {
	findings, err := CheckPythonFile("testdata/clean-view.py", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckPythonFile_FastAPIViewNoSpan(t *testing.T) {
	findings, err := CheckPythonFile("testdata/os001-fastapi.py", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS001" {
		t.Fatalf("expected 1 OS001, got %+v", findings)
	}
}

func TestCheckPythonFile_DjangoViewNoSpan(t *testing.T) {
	findings, err := CheckPythonFile("testdata/os001-django-view.py", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS001" {
		t.Fatalf("expected 1 OS001 for Django view, got %+v", findings)
	}
}
