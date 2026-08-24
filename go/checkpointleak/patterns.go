package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// This file implements a pragmatic, gitignore-style glob pattern matcher
// shared by two consumers: checking whether a candidate file is covered by
// a Git LFS filter rule in .gitattributes, and checking whether an
// untracked candidate file is itself gitignored (used for CL002). Both
// .gitattributes and .gitignore use the same pattern syntax, so one engine
// serves both. This is a deliberate adaptation of the same approach used in
// the author's dotenvleak package's gitignore.go — see DETAILS.md for the
// exact documented scope and limits.
//
// Supported syntax:
//   - blank lines and lines starting with '#' are ignored
//   - a leading '!' negates the pattern (gitattributes doesn't really use
//     negation the way gitignore does, but it is harmless to support)
//   - a leading '/' anchors the pattern to the directory containing the
//     file (rather than matching at any depth below it)
//   - a trailing '/' is stripped (directory-only distinction is irrelevant
//     here since only plain files are ever matched)
//   - '*' matches any run of characters except '/' within one path segment
//   - '?' matches any single character except '/'
//   - '**' as a whole path segment matches zero or more path segments
//   - a pattern containing a '/' anywhere except a single trailing slash is
//     anchored to the file's directory; a pattern with no '/' at all
//     matches the basename at any depth below that directory
//
// NOT supported (documented, deliberate scope limits — see DETAILS.md):
//   - character classes like "[aA]bc" or "[!ab]" are treated literally
//   - escaping a leading '!' or '#' with a backslash
//   - gitattributes' "attribute" syntax beyond splitting off everything
//     after the first run of whitespace following the pattern (i.e. we only
//     care about the pattern column and whether "filter=lfs" appears
//     anywhere in the rest of the line)
type globPattern struct {
	raw       string
	negate    bool
	anchored  bool
	segments  []string
	sourceDir string // absolute dir (forward-slash) the pattern is anchored to
	rest      string // trailing text after the pattern column, for .gitattributes attribute checks
}

// parsePatternFile parses the contents of one gitignore/gitattributes-style
// file. sourceDir is the absolute directory (forward-slash form) the file
// lives in.
func parsePatternFile(content, sourceDir string) []globPattern {
	var out []globPattern
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Split the pattern column from any trailing attributes column(s).
		fields := strings.Fields(trimmed)
		patternField := fields[0]
		rest := strings.Join(fields[1:], " ")

		p := globPattern{raw: trimmed, sourceDir: sourceDir, rest: rest}
		if strings.HasPrefix(patternField, "!") {
			p.negate = true
			patternField = patternField[1:]
		}
		patternField = strings.TrimSuffix(patternField, "/")
		if patternField == "" {
			continue
		}
		if strings.Contains(patternField, "/") {
			p.anchored = true
			patternField = strings.TrimPrefix(patternField, "/")
		}
		p.segments = strings.Split(patternField, "/")
		out = append(out, p)
	}
	return out
}

// matches reports whether this pattern matches relFromSource, the path of a
// candidate file relative to the pattern's sourceDir (forward-slash form,
// no leading slash).
func (p globPattern) matches(relFromSource string) bool {
	pathSegs := strings.Split(relFromSource, "/")
	if !p.anchored {
		return globSegment(p.segments[len(p.segments)-1], pathSegs[len(pathSegs)-1])
	}
	return matchSegments(p.segments, pathSegs)
}

func matchSegments(pattern, pathSegs []string) bool {
	if len(pattern) == 0 {
		return len(pathSegs) == 0
	}
	if pattern[0] == "**" {
		if len(pattern) == 1 {
			return true
		}
		for i := 0; i <= len(pathSegs); i++ {
			if matchSegments(pattern[1:], pathSegs[i:]) {
				return true
			}
		}
		return false
	}
	if len(pathSegs) == 0 {
		return false
	}
	if !globSegment(pattern[0], pathSegs[0]) {
		return false
	}
	return matchSegments(pattern[1:], pathSegs[1:])
}

func globSegment(pattern, segment string) bool {
	ok, err := path.Match(pattern, segment)
	if err != nil {
		return pattern == segment
	}
	return ok
}

// patternChain collects the ordered list of pattern files (named fileName,
// e.g. ".gitattributes" or ".gitignore") that apply to a file at fileDir
// (absolute, forward-slash), walking from repoRoot down to fileDir. Order
// is root-to-leaf so a file closer to the candidate is evaluated later,
// matching real git precedence ("last matching pattern wins" / more
// specific overrides less specific).
func patternChain(repoRoot, fileDir, fileName string) []globPattern {
	repoRoot = filepath.ToSlash(repoRoot)
	fileDir = filepath.ToSlash(fileDir)

	var dirs []string
	dirs = append(dirs, repoRoot)
	if fileDir != repoRoot {
		rel := strings.TrimPrefix(fileDir, repoRoot+"/")
		acc := repoRoot
		for _, seg := range strings.Split(rel, "/") {
			if seg == "" {
				continue
			}
			acc = acc + "/" + seg
			dirs = append(dirs, acc)
		}
	}

	var patterns []globPattern
	for _, dir := range dirs {
		p := filepath.Join(filepath.FromSlash(dir), fileName)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		patterns = append(patterns, parsePatternFile(string(data), dir)...)
	}
	return patterns
}

// matchInChain reports whether absFilePath is matched by the given ordered
// pattern chain, applying "last matching pattern wins" semantics, and
// returns the winning pattern's `rest` (attribute) text, if any.
func matchInChain(patterns []globPattern, absFilePath string) (matched bool, rest string) {
	absFilePath = filepath.ToSlash(absFilePath)
	for _, p := range patterns {
		relFromSource := strings.TrimPrefix(absFilePath, p.sourceDir+"/")
		if relFromSource == absFilePath && p.sourceDir != "" {
			continue
		}
		if p.matches(relFromSource) {
			matched = !p.negate
			rest = p.rest
		}
	}
	return matched, rest
}

// isLFSCovered reports whether absFilePath (inside repoRoot) is covered by
// a Git LFS filter rule declared in any applicable .gitattributes file
// (walking from repoRoot down to the file's directory). "Covered" means the
// winning (last-matching, most-specific) .gitattributes pattern's attribute
// column contains "filter=lfs".
func isLFSCovered(repoRoot, absFilePath string) bool {
	fileDir := filepath.ToSlash(filepath.Dir(absFilePath))
	patterns := patternChain(repoRoot, fileDir, ".gitattributes")
	matched, rest := matchInChain(patterns, absFilePath)
	if !matched {
		return false
	}
	return strings.Contains(rest, "filter=lfs")
}

// isEffectivelyGitignored reports whether absFilePath (inside repoRoot) is
// excluded by any applicable .gitignore (walking from repoRoot down to the
// file's directory), plus repoRoot's .git/info/exclude.
func isEffectivelyGitignored(repoRoot, absFilePath string) bool {
	fileDir := filepath.ToSlash(filepath.Dir(absFilePath))
	patterns := patternChain(repoRoot, fileDir, ".gitignore")

	if data, err := os.ReadFile(filepath.Join(filepath.FromSlash(repoRoot), ".git", "info", "exclude")); err == nil {
		excludePatterns := parsePatternFile(string(data), filepath.ToSlash(repoRoot))
		patterns = append(excludePatterns, patterns...)
	}

	matched, _ := matchInChain(patterns, absFilePath)
	return matched
}
