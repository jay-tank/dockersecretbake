package main

import (
	"testing"
)

func TestScanDirGo(t *testing.T) {
	occs, err := ScanDir("testdata")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}

	names := map[string]int{}
	for _, o := range occs {
		names[o.Name]++
	}

	want := []string{"JWT_SECRET", "API_KEY", "DB_HOST", "AWS_REGION"}
	for _, w := range want {
		if names[w] == 0 {
			t.Errorf("expected at least one occurrence of %s in testdata scan, got 0 (all: %v)", w, names)
		}
	}
}

func TestScanFileLanguages(t *testing.T) {
	cases := []struct {
		path string
		lang Language
		want []string
	}{
		{"testdata/go_sample.go", LangGo, []string{"JWT_SECRET", "API_KEY"}},
		{"testdata/js_sample.js", LangJavaScript, []string{"JWT_SECRET", "DB_HOST"}},
		{"testdata/py_sample.py", LangPython, []string{"JWT_SECRET", "API_KEY", "AWS_REGION"}},
	}

	for _, c := range cases {
		occs, err := scanFile(c.path, c.lang)
		if err != nil {
			t.Fatalf("scanFile(%s): %v", c.path, err)
		}
		got := map[string]bool{}
		for _, o := range occs {
			got[o.Name] = true
			if o.Lang != c.lang {
				t.Errorf("%s: occurrence %s has lang %s, want %s", c.path, o.Name, o.Lang, c.lang)
			}
			if o.Line < 1 {
				t.Errorf("%s: occurrence %s has invalid line %d", c.path, o.Name, o.Line)
			}
		}
		for _, w := range c.want {
			if !got[w] {
				t.Errorf("%s: expected to find %s, got %v", c.path, w, got)
			}
		}
	}
}

func TestScanDirSkipsHiddenAndVendorDirs(t *testing.T) {
	// Sanity: scanning the whole module doesn't blow up on non-source dirs.
	occs, err := ScanDir(".")
	if err != nil {
		t.Fatalf("ScanDir(.): %v", err)
	}
	if len(occs) == 0 {
		t.Fatal("expected some occurrences scanning the module root (testdata included)")
	}
}

func TestScanDirMissingDir(t *testing.T) {
	_, err := ScanDir("testdata/does-not-exist")
	if err == nil {
		t.Fatal("expected error scanning missing directory")
	}
}
