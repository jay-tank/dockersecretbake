package main

import (
	"regexp"
	"strings"
)

// ChangelogEntry represents one version heading found in CHANGELOG.md.
type ChangelogEntry struct {
	// Version is the version string with any leading "v" stripped.
	Version string
	// Line is the 1-based line number of the heading in the file.
	Line int
	// Raw is the full heading line text.
	Raw string
}

// unreleasedRe matches a "## Unreleased" / "## [Unreleased]" heading in any
// letter casing.
var unreleasedRe = regexp.MustCompile(`(?i)^#{1,3}\s*\[?unreleased\]?\s*$`)

// headingVersionRe matches a level-2-or-3 markdown heading that names a
// version, covering the two dominant real-world conventions:
//
//   - Keep a Changelog style: "## [1.2.3] - 2026-01-01" or "## [1.2.3]"
//   - Simple style:           "## 1.2.3" or "## v1.2.3"
//
// The version itself is matched as dot-separated numeric/alphanumeric
// segments (covers semver core plus common pre-release suffixes like
// "1.2.3-rc.1"), optionally wrapped in [] and optionally prefixed with a
// literal "v". Anything after the version on the same line (a date, a link
// reference, trailing punctuation) is ignored.
//
// Documented false negatives (see DETAILS.md for the full list):
//   - Conventional-changelog-style headings that show only a commit range
//     or date with no version number are not matched at all.
//   - A version embedded mid-sentence in a heading (e.g. "## Release of
//     1.2.3") is not matched; the version must be the first token after the
//     optional "v"/"[" marker.
var headingVersionRe = regexp.MustCompile(`^#{1,3}\s*\[?v?([0-9][0-9A-Za-z.\-]*)\]?`)

// ParseChangelog scans CHANGELOG.md content and returns every version
// heading it finds, plus whether an "Unreleased" section heading is present.
func ParseChangelog(content string) (entries []ChangelogEntry, hasUnreleased bool) {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		trimmed := strings.TrimRight(line, "\r")
		if unreleasedRe.MatchString(strings.TrimSpace(trimmed)) {
			hasUnreleased = true
			continue
		}
		if !strings.HasPrefix(strings.TrimSpace(trimmed), "#") {
			continue
		}
		m := headingVersionRe.FindStringSubmatch(strings.TrimSpace(trimmed))
		if m == nil {
			continue
		}
		version := strings.TrimSuffix(m[1], ".")
		entries = append(entries, ChangelogEntry{
			Version: version,
			Line:    i + 1,
			Raw:     trimmed,
		})
	}
	return entries, hasUnreleased
}

// HasVersion reports whether any changelog entry matches version exactly,
// with an optional leading "v" on either side ignored.
func HasVersion(entries []ChangelogEntry, version string) bool {
	target := strings.TrimPrefix(version, "v")
	for _, e := range entries {
		if strings.TrimPrefix(e.Version, "v") == target {
			return true
		}
	}
	return false
}
