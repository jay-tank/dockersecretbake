package main

import (
	"os"
	"testing"
)

// TestTestdataLFSAttributesFixture exercises the LFS-coverage matcher
// against the real fixture file checked into testdata/, so that fixture is
// not just documentation but a load-bearing test input.
func TestTestdataLFSAttributesFixture(t *testing.T) {
	content, err := os.ReadFile("testdata/lfs.gitattributes")
	if err != nil {
		t.Fatal(err)
	}
	patterns := parsePatternFile(string(content), "/repo")

	matched, rest := matchInChain(patterns, "/repo/model.pt")
	if !matched || !containsSubstring(rest, "filter=lfs") {
		t.Errorf("expected /repo/model.pt to be LFS-covered by the fixture")
	}

	matched, rest = matchInChain(patterns, "/repo/model.safetensors")
	if !matched || !containsSubstring(rest, "filter=lfs") {
		t.Errorf("expected /repo/model.safetensors to be LFS-covered by the fixture")
	}

	matched, rest = matchInChain(patterns, "/repo/checkpoints/run1/epoch1.ckpt")
	if !matched || !containsSubstring(rest, "filter=lfs") {
		t.Errorf("expected nested checkpoints/**/*.ckpt to cover /repo/checkpoints/run1/epoch1.ckpt")
	}

	// model.onnx has no matching pattern at all in this fixture.
	matched, _ = matchInChain(patterns, "/repo/model.onnx")
	if matched {
		t.Errorf("expected /repo/model.onnx to have no matching .gitattributes rule")
	}

	// build.log matches a rule, but that rule does not declare filter=lfs.
	matched, rest = matchInChain(patterns, "/repo/build.log")
	if !matched {
		t.Errorf("expected /repo/build.log to match the *.log rule")
	}
	if containsSubstring(rest, "filter=lfs") {
		t.Errorf("expected /repo/build.log's rule to NOT declare filter=lfs")
	}
}

// TestTestdataGitignoreFixture exercises the gitignore matcher against the
// real fixture file checked into testdata/.
func TestTestdataGitignoreFixture(t *testing.T) {
	content, err := os.ReadFile("testdata/checkpoints.gitignore")
	if err != nil {
		t.Fatal(err)
	}
	patterns := parsePatternFile(string(content), "/repo")

	matched, _ := matchInChain(patterns, "/repo/model.ckpt")
	if !matched {
		t.Errorf("expected /repo/model.ckpt to be gitignored by the fixture")
	}

	// The negation re-includes this one specific path.
	matched, _ = matchInChain(patterns, "/repo/checkpoints/keep.ckpt")
	if matched {
		t.Errorf("expected /repo/checkpoints/keep.ckpt to be re-included by the negation")
	}

	matched, _ = matchInChain(patterns, "/repo/model.pt")
	if matched {
		t.Errorf("expected /repo/model.pt to not be matched by a *.ckpt-only gitignore")
	}
}
