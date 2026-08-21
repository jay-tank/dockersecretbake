package main

import (
	"path/filepath"
	"testing"
)

func TestWriteReadManifestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")

	m := Manifest{
		Version:              ManifestVersion,
		PlanFile:             "plan.json",
		TFDir:                "./infra",
		PlanConfigHash:       "sha256:abc",
		TFSourceHashAtRecord: "sha256:def",
		RecordedAt:           nowRFC3339(),
	}

	if err := WriteManifest(path, m); err != nil {
		t.Fatal(err)
	}

	got, err := ReadManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != m {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, m)
	}
}

func TestReadManifest_MissingFile(t *testing.T) {
	_, err := ReadManifest("testdata/does-not-exist.json")
	if err == nil {
		t.Fatal("expected error for missing manifest file")
	}
}

func TestReadManifest_UnparseableFile(t *testing.T) {
	_, err := ReadManifest("testdata/manifest.json")
	if err == nil {
		t.Fatal("expected error for unparseable manifest file")
	}
}
