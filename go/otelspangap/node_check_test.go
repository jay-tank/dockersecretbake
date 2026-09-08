package main

import "testing"

func TestCheckNodeFile_ExpressHandlerNoSpan(t *testing.T) {
	findings, err := CheckNodeFile("testdata/os001-express.js", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS001" || findings[0].Severity != Blocker {
		t.Fatalf("expected 1 OS001 blocker, got %+v", findings)
	}
}

func TestCheckNodeFile_ExpressHandlerWithSpan_Clean(t *testing.T) {
	findings, err := CheckNodeFile("testdata/clean-express.js", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckNodeFile_FastifyHandlerNoSpan(t *testing.T) {
	findings, err := CheckNodeFile("testdata/os001-fastify.ts", IgnoreSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 1 || findings[0].Code != "OS001" {
		t.Fatalf("expected 1 OS001, got %+v", findings)
	}
}
