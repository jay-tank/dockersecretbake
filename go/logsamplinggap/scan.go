package main

import (
	"os"
	"path/filepath"
	"strings"
)

// SourceFile holds the raw content of one file discovered during a scan,
// along with its path (relative to the scan root when possible).
type SourceFile struct {
	Path    string
	Content string
}

var skipDirs = map[string]bool{
	".git":         true,
	"vendor":       true,
	"node_modules": true,
	".venv":        true,
	"venv":         true,
	"__pycache__":  true,
	"dist":         true,
	"build":        true,
}

var scannedExt = map[string]bool{
	".go":   true,
	".py":   true,
	".yaml": true,
	".yml":  true,
}

// ScanDir walks root and returns the content of every source file whose
// extension we recognize (.go, .py, .yaml, .yml). It skips common
// vendor/build/VCS directories.
func ScanDir(root string) ([]SourceFile, error) {
	var files []SourceFile

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !scannedExt[ext] {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}
		files = append(files, SourceFile{Path: rel, Content: string(data)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
