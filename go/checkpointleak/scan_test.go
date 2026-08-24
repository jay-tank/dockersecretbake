package main

import (
	"path/filepath"
	"testing"
)

func TestIsCheckpointFilename_AlwaysFlagExtensions(t *testing.T) {
	always := []string{"model.pt", "model.pth", "model.ckpt", "model.h5", "model.hdf5", "model.safetensors", "model.onnx", "saved_model.pb", "arr.npz"}
	for _, name := range always {
		if !isCheckpointFilename(name, "/repo/some/dir", nil) {
			t.Errorf("expected %s to always be flagged regardless of context", name)
		}
	}
}

func TestIsCheckpointFilename_NonMatchingExtensionsIgnored(t *testing.T) {
	nonMatching := []string{"README.md", "main.go", "data.csv", "notes.txt"}
	for _, name := range nonMatching {
		if isCheckpointFilename(name, "/repo/some/dir", []string{"config.json"}) {
			t.Errorf("expected %s to never be flagged", name)
		}
	}
}

func TestIsCheckpointFilename_PickleRequiresContext(t *testing.T) {
	if isCheckpointFilename("data.pkl", "/repo/notebooks", []string{"analysis.ipynb"}) {
		t.Errorf("a lone .pkl with no ML context should not be flagged")
	}
	if !isCheckpointFilename("data.pkl", "/repo/checkpoints", nil) {
		t.Errorf("a .pkl inside a directory named 'checkpoints' should be flagged")
	}
	if !isCheckpointFilename("model.pickle", "/repo/models/run1", []string{"config.json", "model.pickle"}) {
		t.Errorf("a .pickle sitting next to config.json should be flagged")
	}
}

func TestIsCheckpointFilename_BinRequiresContext(t *testing.T) {
	if isCheckpointFilename("data.bin", "/repo/assets", []string{"data.bin", "readme.txt"}) {
		t.Errorf("a lone .bin with no ML context should not be flagged")
	}
	if !isCheckpointFilename("pytorch_model.bin", "/repo/models/bert-base", []string{"config.json", "pytorch_model.bin", "vocab.txt"}) {
		t.Errorf("pytorch_model.bin next to config.json (HF layout) should be flagged")
	}
	if !isCheckpointFilename("weights.bin", "/repo/checkpoints/epoch1", nil) {
		t.Errorf("a .bin inside a directory named 'checkpoints' should be flagged")
	}
	if !isCheckpointFilename("weights.bin", "/repo/out", []string{"weights.bin", "model.safetensors"}) {
		t.Errorf("a .bin sitting next to a .safetensors file should be flagged")
	}
}

func TestIsModelDirContext_DirectoryNameMarkers(t *testing.T) {
	cases := []struct {
		dir  string
		want bool
	}{
		{"/repo/checkpoints", true},
		{"/repo/model_weights", true},
		{"/repo/models/run-42", true},
		{"/repo/ckpt-latest", true},
		{"/repo/notebooks", false},
		{"/repo/src", false},
	}
	for _, c := range cases {
		got := isModelDirContext(c.dir, nil)
		if got != c.want {
			t.Errorf("isModelDirContext(%q) = %v, want %v", c.dir, got, c.want)
		}
	}
}

func TestFindCheckpointFiles_SkipsExcludedDirs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "model.pt"), "fake weights")
	writeFile(t, filepath.Join(root, "node_modules", "pkg", "model.pt"), "fake weights")
	writeFile(t, filepath.Join(root, "vendor", "lib", "model.pt"), "fake weights")

	found, err := FindCheckpointFiles(root, defaultExcludeDirs)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("expected 1 file found (excluded dirs skipped), got %d: %+v", len(found), found)
	}
	if found[0].RelPath != "model.pt" {
		t.Errorf("expected model.pt, got %s", found[0].RelPath)
	}
}

func TestFindCheckpointFiles_RecordsSize(t *testing.T) {
	root := t.TempDir()
	content := "0123456789"
	writeFile(t, filepath.Join(root, "model.pt"), content)

	found, err := FindCheckpointFiles(root, defaultExcludeDirs)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("expected 1 file, got %d", len(found))
	}
	if found[0].Size != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), found[0].Size)
	}
}
