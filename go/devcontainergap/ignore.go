package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// ignoreLinePattern is the inline suppression convention: a JSONC comment
// containing "devcontainergap:ignore" (optionally followed by a
// comma-separated list of codes) placed on the same line as, or the line
// immediately above, the JSON key a finding is about. With no codes listed
// it suppresses every finding anchored to that line.
const ignoreMarker = "devcontainergap:ignore"

// inlineIgnores scans the raw (pre-strip) devcontainer.json source and
// returns the set of 1-based line numbers carrying an ignore comment, each
// mapped to the specific codes it suppresses (nil/empty = suppress any
// code anchored to that line or the next).
func inlineIgnores(raw []byte) map[int][]string {
	result := make(map[int][]string)
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		idx := strings.Index(line, ignoreMarker)
		if idx == -1 {
			continue
		}
		rest := strings.TrimSpace(line[idx+len(ignoreMarker):])
		rest = strings.TrimPrefix(rest, ":")
		rest = strings.TrimSpace(rest)
		// Strip a trailing block-comment closer if the ignore comment used
		// /* ... */ style.
		rest = strings.TrimSuffix(rest, "*/")
		rest = strings.TrimSpace(rest)
		var codes []string
		if rest != "" {
			for _, c := range strings.Split(rest, ",") {
				c = strings.TrimSpace(c)
				if c != "" {
					codes = append(codes, strings.ToUpper(c))
				}
			}
		}
		result[lineNum] = codes
	}
	return result
}

// isInlineIgnored reports whether a finding anchored at anchorLine (0 means
// "no line association, inline ignore cannot apply") is suppressed by an
// ignore comment on that same line or the line immediately above it.
func isInlineIgnored(ignores map[int][]string, anchorLine int, code string) bool {
	if anchorLine <= 0 {
		return false
	}
	for _, line := range []int{anchorLine, anchorLine - 1} {
		codes, ok := ignores[line]
		if !ok {
			continue
		}
		if len(codes) == 0 {
			return true
		}
		for _, c := range codes {
			if c == code {
				return true
			}
		}
	}
	return false
}

// loadRepoIgnores reads a ".devcontainergapignore" file, if present, from
// the directory containing the devcontainer.json path (walking up to the
// repo-ish root is deliberately not attempted — see DETAILS.md). Each
// non-blank, non-"#"-comment line is a finding code to suppress
// repo-wide, e.g.:
//
//	DC003  # docker-in-docker feature intentionally adds SYS_ADMIN
func loadRepoIgnores(devcontainerPath string) (map[string]bool, error) {
	dir := filepath.Dir(devcontainerPath)
	candidates := []string{
		filepath.Join(dir, ".devcontainergapignore"),
		filepath.Join(dir, "..", ".devcontainergapignore"),
	}

	ignored := make(map[string]bool)
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		scanner := bufio.NewScanner(bytes.NewReader(data))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			code := strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
			code = strings.ToUpper(strings.TrimSpace(code))
			if code != "" {
				ignored[code] = true
			}
		}
		break // only the first candidate found is used
	}
	return ignored, nil
}
