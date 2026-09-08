package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	return path
}

func TestScanDirTestdata(t *testing.T) {
	pools, scannedFiles, err := ScanDir("testdata/src")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if scannedFiles == 0 {
		t.Fatal("expected recognized source files under testdata/src")
	}

	byFile := map[string]PoolConstruction{}
	for _, p := range pools {
		byFile[filepath.Base(p.File)] = p
	}

	cases := []struct {
		file      string
		wantLang  Language
		wantHasML bool
	}{
		{"go_bad.go", LangGo, false},
		{"go_clean.go", LangGo, true},
		{"app_bad.py", LangPython, false},
		{"app_clean.py", LangPython, true},
		{"PoolBad.java", LangJava, false},
		{"PoolClean.java", LangJava, true},
		{"server_bad.js", LangNodePG, false},
		{"server_clean.js", LangNodePG, true},
	}
	for _, c := range cases {
		p, ok := byFile[c.file]
		if !ok {
			t.Errorf("no pool construction found for %s", c.file)
			continue
		}
		if p.Language != c.wantLang {
			t.Errorf("%s: got language %s, want %s", c.file, p.Language, c.wantLang)
		}
		if p.HasMaxLife != c.wantHasML {
			t.Errorf("%s: got HasMaxLife=%v, want %v", c.file, p.HasMaxLife, c.wantHasML)
		}
	}
}

func TestScanDirSkipsDotAndVendorDirs(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".git/hooks/pre-commit.go", `package main
func f() { db, _ := sql.Open("x", "y") }
`)
	writeFile(t, dir, "vendor/pkg/db.go", `package main
func f() { db, _ := sql.Open("x", "y") }
`)
	writeFile(t, dir, "node_modules/lib/server.js", `const pool = new Pool({})`)
	writeFile(t, dir, "real.go", `package main
func f() { db, _ := sql.Open("x", "y") }
`)

	pools, scannedFiles, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if scannedFiles != 1 {
		t.Fatalf("expected 1 scanned file (real.go only), got %d", scannedFiles)
	}
	if len(pools) != 1 || filepath.Base(pools[0].File) != "real.go" {
		t.Fatalf("expected only real.go's construction, got %+v", pools)
	}
}

func TestScanDirNoRecognizedFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "README.md", "nothing to see here")

	pools, scannedFiles, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if scannedFiles != 0 {
		t.Fatalf("expected 0 scanned files, got %d", scannedFiles)
	}
	if len(pools) != 0 {
		t.Fatalf("expected no pools, got %+v", pools)
	}
}

func TestProximityWindowMisses(t *testing.T) {
	dir := t.TempDir()
	var b []byte
	b = append(b, []byte("package main\n\nimport \"database/sql\"\n\nfunc f() {\n\tdb, _ := sql.Open(\"x\", \"y\")\n")...)
	for i := 0; i < proximityWindow+5; i++ {
		b = append(b, []byte("\t_ = 1\n")...)
	}
	b = append(b, []byte("\tdb.SetConnMaxLifetime(0)\n}\n")...)
	writeFile(t, dir, "far.go", string(b))

	pools, _, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(pools) != 1 {
		t.Fatalf("expected 1 pool construction, got %d", len(pools))
	}
	if pools[0].HasMaxLife {
		t.Error("expected HasMaxLife=false when setting is beyond the proximity window (documented v0.1 heuristic limit)")
	}
}
