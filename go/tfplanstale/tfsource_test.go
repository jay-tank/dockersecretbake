package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHashTFSource_Deterministic(t *testing.T) {
	h1, files1, err := HashTFSource("testdata/tfsrc")
	if err != nil {
		t.Fatal(err)
	}
	h2, files2, err := HashTFSource("testdata/tfsrc")
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Fatalf("hash not deterministic: %s != %s", h1, h2)
	}
	if len(files1) != 2 || len(files2) != 2 {
		t.Fatalf("expected 2 .tf files, got %v / %v", files1, files2)
	}
}

func TestHashTFSource_ChangesWhenContentChanges(t *testing.T) {
	h1, _, err := HashTFSource("testdata/tfsrc")
	if err != nil {
		t.Fatal(err)
	}
	h2, _, err := HashTFSource("testdata/tfsrc_edited")
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Fatal("expected different hash for edited source")
	}
}

func TestHashTFSource_WhitespaceNormalization(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("resource \"x\" \"y\" {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h1, _, err := HashTFSource(dir)
	if err != nil {
		t.Fatal(err)
	}

	dir2 := t.TempDir()
	// trailing spaces and CRLF line endings should not change the hash
	if err := os.WriteFile(filepath.Join(dir2, "main.tf"), []byte("resource \"x\" \"y\" {}   \r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h2, _, err := HashTFSource(dir2)
	if err != nil {
		t.Fatal(err)
	}

	if h1 != h2 {
		t.Fatalf("expected whitespace-insensitive hash, got %s != %s", h1, h2)
	}
}

func TestHashTFSource_IgnoresNonTFFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("resource \"x\" \"y\" {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h1, _, err := HashTFSource(dir)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# unrelated docs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h2, _, err := HashTFSource(dir)
	if err != nil {
		t.Fatal(err)
	}

	if h1 != h2 {
		t.Fatal("expected non-.tf files to be ignored")
	}
}

func TestHashTFSource_NoTFFiles(t *testing.T) {
	dir := t.TempDir()
	_, _, err := HashTFSource(dir)
	if err == nil {
		t.Fatal("expected error for directory with no .tf files")
	}
}

func TestHashTFSource_MissingDir(t *testing.T) {
	_, _, err := HashTFSource("testdata/does-not-exist")
	if err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestHashTFSource_NotADirectory(t *testing.T) {
	_, _, err := HashTFSource("testdata/plan.json")
	if err == nil {
		t.Fatal("expected error when path is not a directory")
	}
}
