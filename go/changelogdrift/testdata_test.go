package main

import (
	"os"
	"testing"
)

func TestParseChangelog_TestdataKeepAChangelog(t *testing.T) {
	data, err := os.ReadFile("testdata/keepachangelog.md")
	if err != nil {
		t.Fatal(err)
	}
	entries, hasUnreleased := ParseChangelog(string(data))
	if !hasUnreleased {
		t.Error("expected hasUnreleased true")
	}
	if !HasVersion(entries, "1.2.3") || !HasVersion(entries, "1.2.0") {
		t.Fatalf("expected both versions found, got %+v", entries)
	}
}

func TestParseChangelog_TestdataSimpleStyle(t *testing.T) {
	data, err := os.ReadFile("testdata/simple-style.md")
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := ParseChangelog(string(data))
	if !HasVersion(entries, "1.2.3") || !HasVersion(entries, "1.2.0") {
		t.Fatalf("expected both versions found, got %+v", entries)
	}
}

func TestParseChangelog_TestdataConventionalCommitsStyleIsFalseNegative(t *testing.T) {
	data, err := os.ReadFile("testdata/conventional-commits-style.md")
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := ParseChangelog(string(data))
	if len(entries) != 0 {
		t.Fatalf("documented false negative: expected no versions parsed from commit-range headings, got %+v", entries)
	}
}
