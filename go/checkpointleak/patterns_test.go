package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGlobPatternMatching(t *testing.T) {
	cases := []struct {
		name          string
		pattern       string
		sourceDir     string
		relFromSource string
		want          bool
	}{
		{"extension glob matches at any depth", "*.pt", "/repo", "model.pt", true},
		{"extension glob matches nested", "*.pt", "/repo", "checkpoints/model.pt", true},
		{"extension glob no match", "*.pt", "/repo", "model.pth", false},
		{"anchored path matches only that path", "/weights/*.bin", "/repo", "weights/a.bin", true},
		{"anchored path does not match elsewhere", "/weights/*.bin", "/repo", "other/weights/a.bin", false},
		{"double star prefix", "**/*.safetensors", "/repo", "a/b/model.safetensors", true},
		{"double star suffix", "checkpoints/**", "/repo", "checkpoints/deep/a.pt", true},
		{"unrelated pattern does not match", "*.log", "/repo", "model.pt", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parsed := parsePatternFile(c.pattern, c.sourceDir)
			if len(parsed) != 1 {
				t.Fatalf("expected 1 parsed pattern, got %d", len(parsed))
			}
			got := parsed[0].matches(c.relFromSource)
			if got != c.want {
				t.Errorf("pattern %q against %q = %v, want %v", c.pattern, c.relFromSource, got, c.want)
			}
		})
	}
}

func TestGitattributesLFSAttributeParsing(t *testing.T) {
	content := "*.pt filter=lfs diff=lfs merge=lfs -text\n*.log text\n"
	patterns := parsePatternFile(content, "/repo")
	if len(patterns) != 2 {
		t.Fatalf("expected 2 patterns, got %d", len(patterns))
	}

	matched, rest := matchInChain(patterns, "/repo/model.pt")
	if !matched {
		t.Fatalf("expected *.pt to match model.pt")
	}
	if !containsSubstring(rest, "filter=lfs") {
		t.Errorf("expected rest to contain filter=lfs, got %q", rest)
	}

	matched, rest = matchInChain(patterns, "/repo/build.log")
	if !matched {
		t.Fatalf("expected *.log to match build.log")
	}
	if containsSubstring(rest, "filter=lfs") {
		t.Errorf("expected build.log's rule to NOT declare filter=lfs, got %q", rest)
	}
}

func TestIsLFSCoveredWalksUpChain(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, ".gitattributes"), []byte("*.pt filter=lfs diff=lfs merge=lfs -text\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	subDir := filepath.Join(root, "checkpoints")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	covered := filepath.Join(subDir, "model.pt")
	if err := os.WriteFile(covered, []byte("fake weights"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !isLFSCovered(root, covered) {
		t.Errorf("expected %s to be covered by root .gitattributes", covered)
	}

	uncovered := filepath.Join(subDir, "model.ckpt")
	if err := os.WriteFile(uncovered, []byte("fake weights"), 0o644); err != nil {
		t.Fatal(err)
	}
	if isLFSCovered(root, uncovered) {
		t.Errorf("expected %s to NOT be covered by any LFS rule", uncovered)
	}

	// A nested .gitattributes can narrow / add coverage further down the tree.
	if err := os.WriteFile(filepath.Join(subDir, ".gitattributes"), []byte("*.ckpt filter=lfs diff=lfs merge=lfs -text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !isLFSCovered(root, uncovered) {
		t.Errorf("expected %s to now be covered by the nested .gitattributes", uncovered)
	}
}

func TestIsEffectivelyGitignored(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.ckpt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ignored := filepath.Join(root, "model.ckpt")
	if err := os.WriteFile(ignored, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !isEffectivelyGitignored(root, ignored) {
		t.Errorf("expected %s to be gitignored", ignored)
	}

	notIgnored := filepath.Join(root, "model.pt")
	if err := os.WriteFile(notIgnored, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}
	if isEffectivelyGitignored(root, notIgnored) {
		t.Errorf("expected %s to NOT be gitignored", notIgnored)
	}
}
