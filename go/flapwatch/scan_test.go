package main

import (
	"path/filepath"
	"testing"
)

func TestParseRuleFile(t *testing.T) {
	data := []byte(`
groups:
  - name: g1
    rules:
      - alert: A
        expr: up == 0
        for: 5m
      - record: r1
        expr: sum(up)
`)
	rf, err := ParseRuleFile("test.yml", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rf.Groups) != 1 || len(rf.Groups[0].Rules) != 2 {
		t.Fatalf("unexpected parse result: %+v", rf)
	}
	if rf.Groups[0].Rules[0].Alert != "A" || rf.Groups[0].Rules[0].For != "5m" {
		t.Errorf("unexpected first rule: %+v", rf.Groups[0].Rules[0])
	}
	if rf.Groups[0].Rules[1].Record != "r1" {
		t.Errorf("unexpected second rule: %+v", rf.Groups[0].Rules[1])
	}
}

func TestParseRuleFileNoGroups(t *testing.T) {
	_, err := ParseRuleFile("test.yml", []byte("notgroups:\n  - name: foo\n"))
	if err == nil {
		t.Fatal("expected error for missing groups: key, got nil")
	}
}

func TestParseRuleFileInvalidYAML(t *testing.T) {
	_, err := ParseRuleFile("test.yml", []byte("this: [is not\n  valid yaml\n"))
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestLoadRuleFilesDirectory(t *testing.T) {
	files, err := LoadRuleFiles(filepath.Join("testdata", "mixed"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
}

func TestLoadRuleFilesSingleFile(t *testing.T) {
	files, err := LoadRuleFiles(filepath.Join("testdata", "clean", "rules.yml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
}

func TestLoadRuleFilesMissingPath(t *testing.T) {
	_, err := LoadRuleFiles(filepath.Join("testdata", "does-not-exist"))
	if err == nil {
		t.Fatal("expected error for missing path, got nil")
	}
}
