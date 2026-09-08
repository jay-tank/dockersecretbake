package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// skipDirNames are directories never descended into during a recursive scan.
var skipDirNames = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".venv":        true,
	"venv":         true,
	"__pycache__":  true,
	"dist":         true,
	"build":        true,
}

// SourceFile is one source file selected for scanning, tagged with the
// language its extension implies.
type SourceFile struct {
	Path string
	Lang Lang
}

// Lang identifies which per-language heuristic scanner applies to a file.
type Lang string

const (
	LangGo     Lang = "go"
	LangPython Lang = "python"
	LangNode   Lang = "node"
)

// CollectFiles returns every source file under path (or path itself, if it
// names a single file) that this tool knows how to scan, sorted for
// deterministic output.
func CollectFiles(path string) ([]SourceFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("resolving path: %w", err)
	}

	if !info.IsDir() {
		lang, ok := langForFile(path)
		if !ok {
			return nil, fmt.Errorf("%s is not a recognized Go/Python/Node source file", path)
		}
		return []SourceFile{{Path: path, Lang: lang}}, nil
	}

	var files []SourceFile
	err = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirNames[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if lang, ok := langForFile(p); ok {
			files = append(files, SourceFile{Path: p, Lang: lang})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walking %s: %w", path, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Go/Python/Node source files found under %s", path)
	}
	return files, nil
}

// langForFile classifies a path by extension, excluding test files (which
// never contain the production entrypoints this tool looks for).
func langForFile(p string) (Lang, bool) {
	base := filepath.Base(p)
	switch {
	case strings.HasSuffix(base, "_test.go"):
		return "", false
	case strings.HasSuffix(base, ".go"):
		return LangGo, true
	case strings.HasSuffix(base, ".test.js"), strings.HasSuffix(base, ".test.ts"),
		strings.HasSuffix(base, ".spec.js"), strings.HasSuffix(base, ".spec.ts"):
		return "", false
	case strings.HasSuffix(base, ".py"):
		if strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py") {
			return "", false
		}
		return LangPython, true
	case strings.HasSuffix(base, ".js"), strings.HasSuffix(base, ".ts"):
		return LangNode, true
	default:
		return "", false
	}
}
