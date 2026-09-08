package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// IgnoreSet holds suppressions loaded from a `.layerleakgapignore` file
// (one entry per line: `<code>` to ignore a code everywhere, or
// `<file>:<line>` to ignore any finding on that exact line) plus inline
// `# layerleakgap:ignore` comments found on a flagged line itself.
type IgnoreSet struct {
	codes     map[string]bool
	locations map[string]bool // "file:line"
}

// LoadIgnoreFile reads a `.layerleakgapignore` file if present next to dir
// (or dir itself if dir is a file's directory). A missing file is not an
// error — it simply means nothing is ignored.
func LoadIgnoreFile(dir string) (*IgnoreSet, error) {
	set := &IgnoreSet{codes: map[string]bool{}, locations: map[string]bool{}}

	path := filepath.Join(dir, ".layerleakgapignore")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return set, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, ":") {
			set.locations[line] = true
		} else {
			set.codes[strings.ToUpper(line)] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return set, nil
}

// Suppresses reports whether a finding should be dropped: either its code
// is globally ignored, or its exact file:line location is ignored.
func (s *IgnoreSet) Suppresses(f Finding) bool {
	if s == nil {
		return false
	}
	if s.codes[strings.ToUpper(f.Code)] {
		return true
	}
	key := f.File + ":" + strconv.Itoa(f.Line)
	return s.locations[key]
}

// inlineIgnorePattern matches a trailing `# layerleakgap:ignore` comment
// (anywhere in the line, case-insensitive on the keyword).
const inlineIgnoreMarker = "layerleakgap:ignore"

// LinesWithInlineIgnore scans a Dockerfile's raw source and returns the set
// of line numbers carrying an inline `# layerleakgap:ignore` comment.
func LinesWithInlineIgnore(path string) (map[int]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := map[int]bool{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		if strings.Contains(strings.ToLower(scanner.Text()), inlineIgnoreMarker) {
			out[lineNum] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
