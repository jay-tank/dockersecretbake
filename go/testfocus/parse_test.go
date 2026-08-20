package main

import (
	"os"
	"strings"
	"testing"
)

func TestParseProfile_Basic(t *testing.T) {
	data, err := os.ReadFile("testdata/coverage.out")
	if err != nil {
		t.Fatal(err)
	}

	got, err := ParseProfile(strings.NewReader(string(data)))
	if err != nil {
		t.Fatalf("ParseProfile: %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("expected 3 files, got %d: %+v", len(got), got)
	}

	foo := got["github.com/example/app/foo.go"]
	if foo.Statements != 4 || foo.CoveredStatements != 2 {
		t.Fatalf("foo.go: got %+v", foo)
	}
	if pct := foo.Percent(); pct != 50 {
		t.Fatalf("foo.go percent: got %v, want 50", pct)
	}

	bar := got["github.com/example/app/bar.go"]
	if pct := bar.Percent(); pct != 100 {
		t.Fatalf("bar.go percent: got %v, want 100", pct)
	}

	baz := got["github.com/example/app/baz.go"]
	if pct := baz.Percent(); pct != 0 {
		t.Fatalf("baz.go percent: got %v, want 0", pct)
	}
}

func TestParseProfile_NoModeHeader(t *testing.T) {
	input := "github.com/example/app/foo.go:5.2,7.16 2 1\n"
	got, err := ParseProfile(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseProfile: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 file, got %d", len(got))
	}
}

func TestParseProfile_MalformedLine(t *testing.T) {
	input := "mode: set\nnot a valid line\n"
	_, err := ParseProfile(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for malformed line, got nil")
	}
}

func TestParseProfile_BlankLinesIgnored(t *testing.T) {
	input := "mode: set\n\ngithub.com/example/app/foo.go:5.2,7.16 2 1\n\n"
	got, err := ParseProfile(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseProfile: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 file, got %d", len(got))
	}
}

func TestFileCoverage_PercentZeroStatements(t *testing.T) {
	fc := FileCoverage{}
	if pct := fc.Percent(); pct != 0 {
		t.Fatalf("expected 0, got %v", pct)
	}
}
