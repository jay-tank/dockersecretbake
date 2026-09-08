package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ignoreComments are the inline suppression markers recognized on the same
// source line as a flagged entrypoint, one per language's comment syntax.
var ignoreComments = []string{
	"otelspangap:ignore",
}

// IgnoreSet holds file:line pairs loaded from a .otelspangapignore file,
// keyed by "cleaned-path:line".
type IgnoreSet map[string]bool

// LoadIgnoreFile reads a .otelspangapignore file located directly inside
// root (root may be a file or a directory; the ignore file is looked up
// next to it, or inside it if root is a directory). A missing file is not
// an error — it simply means nothing is ignored by path.
//
// Each non-blank, non-"#"-comment line must be "relative/or/absolute/path:line".
func LoadIgnoreFile(root string) (IgnoreSet, error) {
	dir := root
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		dir = filepath.Dir(root)
	}

	ignorePath := filepath.Join(dir, ".otelspangapignore")
	f, err := os.Open(ignorePath)
	if os.IsNotExist(err) {
		return IgnoreSet{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	set := IgnoreSet{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.LastIndex(line, ":")
		if idx < 0 {
			continue
		}
		p, lineNo := line[:idx], line[idx+1:]
		if _, err := strconv.Atoi(lineNo); err != nil {
			continue
		}
		set[filepath.Clean(p)+":"+lineNo] = true
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return set, nil
}

// Ignored reports whether the given file:line is suppressed via the
// .otelspangapignore file.
func (s IgnoreSet) Ignored(file string, line int) bool {
	key := filepath.Clean(file) + ":" + strconv.Itoa(line)
	return s[key]
}

// HasInlineIgnore reports whether the given source line's text carries one
// of the recognized inline suppression comments
// ("// otelspangap:ignore", "# otelspangap:ignore", etc. — the marker
// itself is language-agnostic, only the comment syntax around it varies,
// so a plain substring check is sufficient and works across all three
// languages this tool scans).
func HasInlineIgnore(lineText string) bool {
	for _, marker := range ignoreComments {
		if strings.Contains(lineText, marker) {
			return true
		}
	}
	return false
}
