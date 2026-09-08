package main

import "testing"

func TestCollectFiles_Directory(t *testing.T) {
	files, err := CollectFiles("testdata")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("expected at least one file collected from testdata")
	}
	for _, f := range files {
		if f.Lang == "" {
			t.Fatalf("file %s has no language assigned", f.Path)
		}
	}
}

func TestCollectFiles_SingleFile(t *testing.T) {
	files, err := CollectFiles("testdata/os001-http-handler.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 || files[0].Lang != LangGo {
		t.Fatalf("expected a single Go file, got %+v", files)
	}
}

func TestCollectFiles_UnrecognizedFile(t *testing.T) {
	_, err := CollectFiles("testdata/README.does-not-exist")
	if err == nil {
		t.Fatal("expected an error for a missing path")
	}
}
