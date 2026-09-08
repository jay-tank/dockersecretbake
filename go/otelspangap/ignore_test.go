package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadIgnoreFile_MissingFileIsNotError(t *testing.T) {
	set, err := LoadIgnoreFile(t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(set) != 0 {
		t.Fatalf("expected empty ignore set, got %+v", set)
	}
}

func TestLoadIgnoreFile_ParsesEntries(t *testing.T) {
	dir := t.TempDir()
	content := "# a comment\n\nserver.go:12\nhandlers/user.go:34\n"
	if err := os.WriteFile(filepath.Join(dir, ".otelspangapignore"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	set, err := LoadIgnoreFile(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !set.Ignored("server.go", 12) {
		t.Fatal("expected server.go:12 to be ignored")
	}
	if !set.Ignored("handlers/user.go", 34) {
		t.Fatal("expected handlers/user.go:34 to be ignored")
	}
	if set.Ignored("server.go", 13) {
		t.Fatal("did not expect server.go:13 to be ignored")
	}
}

func TestHasInlineIgnore(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"func f() { // otelspangap:ignore", true},
		{"def f():  # otelspangap:ignore", true},
		{"app.get('/x', handler) // otelspangap:ignore", true},
		{"func f() {", false},
	}
	for _, c := range cases {
		if got := HasInlineIgnore(c.line); got != c.want {
			t.Errorf("HasInlineIgnore(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}
