package main

import "testing"

func TestParseChangelog_KeepAChangelogStyle(t *testing.T) {
	content := `# Changelog

## [Unreleased]

## [1.2.3] - 2026-01-01
### Added
- Something

## [1.2.0] - 2025-12-01
### Fixed
- Something else
`
	entries, hasUnreleased := ParseChangelog(content)
	if !hasUnreleased {
		t.Error("expected hasUnreleased to be true")
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(entries), entries)
	}
	if entries[0].Version != "1.2.3" {
		t.Errorf("got %q, want 1.2.3", entries[0].Version)
	}
	if entries[1].Version != "1.2.0" {
		t.Errorf("got %q, want 1.2.0", entries[1].Version)
	}
}

func TestParseChangelog_SimpleStyle(t *testing.T) {
	content := `# Changelog

## v1.2.3
- Something

## 1.2.0
- Something else
`
	entries, hasUnreleased := ParseChangelog(content)
	if hasUnreleased {
		t.Error("expected hasUnreleased to be false")
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(entries), entries)
	}
	if entries[0].Version != "1.2.3" {
		t.Errorf("got %q, want 1.2.3", entries[0].Version)
	}
	if entries[1].Version != "1.2.0" {
		t.Errorf("got %q, want 1.2.0", entries[1].Version)
	}
}

func TestParseChangelog_PrereleaseSuffix(t *testing.T) {
	content := "## [1.2.3-rc.1] - 2026-01-01\n"
	entries, _ := ParseChangelog(content)
	if len(entries) != 1 || entries[0].Version != "1.2.3-rc.1" {
		t.Fatalf("got %+v, want single entry 1.2.3-rc.1", entries)
	}
}

func TestParseChangelog_UnreleasedCaseInsensitive(t *testing.T) {
	content := "## UNRELEASED\n\n## [1.0.0]\n"
	_, hasUnreleased := ParseChangelog(content)
	if !hasUnreleased {
		t.Error("expected hasUnreleased to be true for 'UNRELEASED' heading")
	}
}

func TestParseChangelog_NoVersionHeadingsIsDocumentedFalseNegative(t *testing.T) {
	// Conventional-changelog-style output with no visible version number
	// in the heading is a documented false negative (see DETAILS.md).
	content := "## https://github.com/example/repo/compare/abc123...def456 (2026-01-01)\n"
	entries, _ := ParseChangelog(content)
	if len(entries) != 0 {
		t.Fatalf("got %+v, want no entries matched (documented limitation)", entries)
	}
}

func TestHasVersion(t *testing.T) {
	entries := []ChangelogEntry{{Version: "1.2.3"}, {Version: "v1.0.0"}}
	if !HasVersion(entries, "1.2.3") {
		t.Error("expected 1.2.3 to be found")
	}
	if !HasVersion(entries, "v1.2.3") {
		t.Error("expected v1.2.3 (with prefix) to match 1.2.3 entry")
	}
	if !HasVersion(entries, "1.0.0") {
		t.Error("expected 1.0.0 to match v1.0.0 entry")
	}
	if HasVersion(entries, "9.9.9") {
		t.Error("did not expect 9.9.9 to be found")
	}
}
