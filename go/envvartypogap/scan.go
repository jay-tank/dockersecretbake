package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Language identifies which source-file family a match was found in. It is
// informational only (used in JSON output) — the extraction patterns
// themselves are language-specific but the comparison logic afterward is
// language-agnostic (an env var name is just a string wherever it came from).
type Language string

const (
	LangGo         Language = "go"
	LangJavaScript Language = "javascript"
	LangPython     Language = "python"
)

// Occurrence is one place in the source tree where an env var name literal
// was read.
type Occurrence struct {
	Name string   `json:"name"`
	File string   `json:"file"`
	Line int      `json:"line"`
	Lang Language `json:"language"`
}

// envReadPattern is one documented call shape envvartypogap recognizes.
// Group 1 must capture the literal env var name. See README.md / DETAILS.md
// for the full documented list and its known gaps — a name built via string
// concatenation or a variable (e.g. os.Getenv(prefix+"_SECRET")) is never
// matched. This is a deliberate, honest limitation of regex/text matching,
// not a bug.
type envReadPattern struct {
	lang Language
	re   *regexp.Regexp
}

var envReadPatterns = []envReadPattern{
	// Go: os.Getenv("X"), os.LookupEnv("X")
	{LangGo, regexp.MustCompile(`\bos\.Getenv\(\s*"([A-Za-z_][A-Za-z0-9_]*)"\s*\)`)},
	{LangGo, regexp.MustCompile(`\bos\.LookupEnv\(\s*"([A-Za-z_][A-Za-z0-9_]*)"\s*\)`)},

	// JavaScript/TypeScript: process.env.X, process.env["X"], process.env['X']
	{LangJavaScript, regexp.MustCompile(`\bprocess\.env\.([A-Za-z_][A-Za-z0-9_]*)\b`)},
	{LangJavaScript, regexp.MustCompile(`\bprocess\.env\[\s*['"]([A-Za-z_][A-Za-z0-9_]*)['"]\s*\]`)},

	// Python: os.environ["X"], os.environ.get("X"), os.getenv("X")
	{LangPython, regexp.MustCompile(`\bos\.environ\[\s*['"]([A-Za-z_][A-Za-z0-9_]*)['"]\s*\]`)},
	{LangPython, regexp.MustCompile(`\bos\.environ\.get\(\s*['"]([A-Za-z_][A-Za-z0-9_]*)['"]\s*`)},
	{LangPython, regexp.MustCompile(`\bos\.getenv\(\s*['"]([A-Za-z_][A-Za-z0-9_]*)['"]\s*`)},
}

var extLanguage = map[string]Language{
	".go":  LangGo,
	".js":  LangJavaScript,
	".jsx": LangJavaScript,
	".ts":  LangJavaScript,
	".tsx": LangJavaScript,
	".mjs": LangJavaScript,
	".cjs": LangJavaScript,
	".py":  LangPython,
}

// ScanDir walks root and returns every env-var-read occurrence found in
// files whose extension envvartypogap recognizes. Results are sorted by
// file then line for deterministic output.
func ScanDir(root string) ([]Occurrence, error) {
	var occs []Occurrence

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name != "." && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if name == "node_modules" || name == "vendor" || name == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}

		lang, ok := extLanguage[filepath.Ext(path)]
		if !ok {
			return nil
		}

		fileOccs, err := scanFile(path, lang)
		if err != nil {
			return err
		}
		occs = append(occs, fileOccs...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(occs, func(i, j int) bool {
		if occs[i].File != occs[j].File {
			return occs[i].File < occs[j].File
		}
		return occs[i].Line < occs[j].Line
	})

	return occs, nil
}

func scanFile(path string, lang Language) ([]Occurrence, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var occs []Occurrence
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		for _, p := range envReadPatterns {
			if p.lang != lang {
				continue
			}
			matches := p.re.FindAllStringSubmatch(line, -1)
			for _, m := range matches {
				occs = append(occs, Occurrence{
					Name: m[1],
					File: path,
					Line: lineNo,
					Lang: lang,
				})
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return occs, nil
}
