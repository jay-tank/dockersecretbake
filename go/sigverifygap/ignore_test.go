package main

import "testing"

func TestLoadIgnoreList_MissingFileIsNotError(t *testing.T) {
	list, err := LoadIgnoreList("testdata/bad-ghactions")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if list == nil {
		t.Fatalf("expected non-nil empty list")
	}
	if list.Matches("anything", "anything") {
		t.Fatalf("empty list should match nothing")
	}
}

func TestLoadIgnoreList_ParsesPatternsAndSkipsComments(t *testing.T) {
	list, err := LoadIgnoreList("testdata/ignore-tree")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !list.Matches("dev-only.yaml", "") {
		t.Fatalf("expected dev-only.yaml pattern to be loaded")
	}
	if list.Matches("unrelated.yaml", "") {
		t.Fatalf("did not expect unrelated.yaml to match")
	}
}
