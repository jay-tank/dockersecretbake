package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func TestFindDockerfilesSingleFile(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "custom.txt", "FROM alpine\n")

	found, err := FindDockerfiles(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(found) != 1 || found[0] != path {
		t.Fatalf("got %v, want [%s]", found, path)
	}
}

func TestFindDockerfilesDirectory(t *testing.T) {
	dir := t.TempDir()
	writeTempFile(t, dir, "Dockerfile", "FROM alpine\n")
	writeTempFile(t, dir, "Dockerfile.prod", "FROM alpine\n")
	writeTempFile(t, dir, "README.md", "not a dockerfile\n")

	found, err := FindDockerfiles(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("got %d files, want 2: %v", len(found), found)
	}
}

func TestFindDockerfilesDirectoryEmpty(t *testing.T) {
	dir := t.TempDir()
	writeTempFile(t, dir, "README.md", "nothing here\n")

	_, err := FindDockerfiles(dir)
	if err == nil {
		t.Fatal("expected error for directory with no Dockerfile, got nil")
	}
}

func TestFindDockerfilesMissingPath(t *testing.T) {
	_, err := FindDockerfiles("/no/such/path")
	if err == nil {
		t.Fatal("expected error for missing path, got nil")
	}
}

func TestParseFileEnvModernForm(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", "FROM alpine\nENV FOO=bar\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 1 {
		t.Fatalf("got %d instructions, want 1: %+v", len(instructions), instructions)
	}
	got := instructions[0]
	if got.Kind != "ENV" || got.Key != "FOO" || got.Value != "bar" || !got.HasValue {
		t.Errorf("got %+v", got)
	}
	if got.Line != 2 {
		t.Errorf("got line %d, want 2", got.Line)
	}
}

func TestParseFileEnvLegacyForm(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", "ENV FOO bar baz\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 1 {
		t.Fatalf("got %d instructions, want 1: %+v", len(instructions), instructions)
	}
	got := instructions[0]
	if got.Key != "FOO" || got.Value != "bar baz" {
		t.Errorf("got %+v", got)
	}
}

func TestParseFileEnvMultiVarPerLine(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", `ENV FOO=1 BAR=2 BAZ="quoted value"`+"\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 3 {
		t.Fatalf("got %d instructions, want 3: %+v", len(instructions), instructions)
	}
	want := map[string]string{"FOO": "1", "BAR": "2", "BAZ": "quoted value"}
	for _, ins := range instructions {
		if want[ins.Key] != ins.Value {
			t.Errorf("key %s: got value %q, want %q", ins.Key, ins.Value, want[ins.Key])
		}
	}
}

func TestParseFileArgWithDefault(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", "ARG VERSION=1.2.3\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 1 {
		t.Fatalf("got %d instructions, want 1", len(instructions))
	}
	got := instructions[0]
	if got.Kind != "ARG" || got.Key != "VERSION" || got.Value != "1.2.3" || !got.HasValue {
		t.Errorf("got %+v", got)
	}
}

func TestParseFileArgWithoutDefault(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", "ARG BUILD_SECRET\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 1 {
		t.Fatalf("got %d instructions, want 1", len(instructions))
	}
	got := instructions[0]
	if got.Kind != "ARG" || got.Key != "BUILD_SECRET" || got.HasValue {
		t.Errorf("got %+v, want HasValue=false", got)
	}
}

func TestParseFileLineContinuation(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", "ENV FOO=bar \\\n    BAZ=qux\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 2 {
		t.Fatalf("got %d instructions, want 2: %+v", len(instructions), instructions)
	}
}

func TestParseFileIgnoresCommentsAndOtherInstructions(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", "# comment\nFROM alpine\nRUN echo hi\nENV FOO=bar\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 1 {
		t.Fatalf("got %d instructions, want 1: %+v", len(instructions), instructions)
	}
}

func TestParseFileCaseInsensitiveKeyword(t *testing.T) {
	dir := t.TempDir()
	path := writeTempFile(t, dir, "Dockerfile", "env FOO=bar\narg BAZ=qux\n")

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 2 {
		t.Fatalf("got %d instructions, want 2: %+v", len(instructions), instructions)
	}
}

func TestParseFileMultiStageMultipleFrom(t *testing.T) {
	dir := t.TempDir()
	content := `FROM golang:1.23 AS builder
ARG BUILD_SECRET
ENV CGO_ENABLED=0

FROM alpine:3.20
ENV APP_ENV=production
`
	path := writeTempFile(t, dir, "Dockerfile", content)

	instructions, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(instructions) != 3 {
		t.Fatalf("got %d instructions, want 3: %+v", len(instructions), instructions)
	}
}
