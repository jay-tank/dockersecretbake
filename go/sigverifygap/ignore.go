package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// ignoreMarker is the inline comment marker that suppresses a single
// matched line — a triggering pipeline step, or a Kubernetes image
// reference — for images/steps that are intentionally unverified (e.g. a
// local dev-only base image). It only works on lines the raw-text scanner
// sees directly (not on YAML values that have already had their comments
// stripped by a YAML parser), which is exactly how this tool matches lines.
const ignoreMarker = "sigverifygap:ignore"

// IgnoreList holds substring patterns loaded from a .sigverifygapignore
// file. A pattern matches if it is a substring of either the file's
// relative path or the text of the matched line (command or image
// reference).
type IgnoreList struct {
	patterns []string
}

// LoadIgnoreList reads "<root>/.sigverifygapignore" if it exists. Blank
// lines and lines starting with "#" are skipped. A missing file is not an
// error — it just means no patterns are ignored.
func LoadIgnoreList(root string) (*IgnoreList, error) {
	path := filepath.Join(root, ".sigverifygapignore")
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &IgnoreList{}, nil
		}
		return nil, err
	}
	defer f.Close()

	var patterns []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return &IgnoreList{patterns: patterns}, nil
}

// Matches reports whether relPath or text contains any loaded ignore
// pattern as a substring.
func (l *IgnoreList) Matches(relPath, text string) bool {
	if l == nil {
		return false
	}
	for _, p := range l.patterns {
		if strings.Contains(relPath, p) || strings.Contains(text, p) {
			return true
		}
	}
	return false
}

// lineIgnored reports whether a single raw line should be skipped: either it
// carries the inline ignore marker, or it (or the file it came from) matches
// the loaded .sigverifygapignore list.
func lineIgnored(list *IgnoreList, relPath, line string) bool {
	if strings.Contains(line, ignoreMarker) {
		return true
	}
	return list.Matches(relPath, line)
}
