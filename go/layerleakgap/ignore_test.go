package main

import "testing"

func TestIgnoreFileByCode(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(dir+"/.layerleakgapignore", "LL003\n"); err != nil {
		t.Fatal(err)
	}
	set, err := LoadIgnoreFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !set.Suppresses(Finding{Code: "LL003", File: "x", Line: 1}) {
		t.Error("expected LL003 to be suppressed by code")
	}
	if set.Suppresses(Finding{Code: "LL001", File: "x", Line: 1}) {
		t.Error("did not expect LL001 to be suppressed")
	}
}

func TestIgnoreFileByLocation(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(dir+"/.layerleakgapignore", "Dockerfile:5\n"); err != nil {
		t.Fatal(err)
	}
	set, err := LoadIgnoreFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !set.Suppresses(Finding{Code: "LL001", File: "Dockerfile", Line: 5}) {
		t.Error("expected file:line to be suppressed")
	}
	if set.Suppresses(Finding{Code: "LL001", File: "Dockerfile", Line: 6}) {
		t.Error("did not expect a different line to be suppressed")
	}
}

func TestIgnoreFileMissingIsNoOp(t *testing.T) {
	set, err := LoadIgnoreFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if set.Suppresses(Finding{Code: "LL001"}) {
		t.Error("expected no suppression with no ignore file")
	}
}

func TestInlineIgnoreComment(t *testing.T) {
	path := t.TempDir() + "/Dockerfile"
	if err := writeFile(path, "FROM alpine\nENV DB_PASSWORD=hunter2reallylong # layerleakgap:ignore\n"); err != nil {
		t.Fatal(err)
	}
	lines, err := LinesWithInlineIgnore(path)
	if err != nil {
		t.Fatal(err)
	}
	if !lines[2] {
		t.Errorf("expected line 2 flagged for inline ignore, got %v", lines)
	}
}
