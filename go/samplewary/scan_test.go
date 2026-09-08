package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDir_FindsRecognizedExtensionsAndSkipsVendor(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "a.go"), "package a")
	mustWrite(t, filepath.Join(dir, "b.py"), "import x")
	mustWrite(t, filepath.Join(dir, "c.yaml"), "k: v")
	mustWrite(t, filepath.Join(dir, "d.txt"), "ignored")
	mustWrite(t, filepath.Join(dir, "vendor", "e.go"), "package e")

	files, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir failed: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d: %+v", len(files), files)
	}
}

func TestScanDir_MissingDirReturnsError(t *testing.T) {
	if _, err := ScanDir("/no/such/dir/really"); err == nil {
		t.Error("expected an error for a missing directory")
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}
