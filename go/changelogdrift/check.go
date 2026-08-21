package main

import "fmt"

// CheckManifests compares each manifest's version against the parsed
// changelog and returns any drift findings. entries and hasUnreleased come
// from ParseChangelog.
func CheckManifests(manifests []Manifest, entries []ChangelogEntry, hasUnreleased bool) []Finding {
	var findings []Finding
	for _, m := range manifests {
		if HasVersion(entries, m.Version) {
			continue
		}

		findings = append(findings, Finding{
			Code:      CD001,
			Severity:  Blocker,
			Ecosystem: m.Ecosystem,
			Manifest:  m.Path,
			Version:   m.Version,
			Message: fmt.Sprintf(
				"%s declares version %s but CHANGELOG.md has no matching heading",
				m.Path, m.Version,
			),
		})

		// CD002 is a weaker, secondary signal about the same manifest: only
		// raise it when CD001 didn't already fire (CD001 is strictly more
		// precise about the same underlying problem), there is no
		// Unreleased section to explain the gap, and there is at least one
		// dated entry so we have something to compare against.
		if !hasUnreleased && len(entries) > 0 && entries[0].Version != m.Version {
			findings = append(findings, Finding{
				Code:      CD002,
				Severity:  Warning,
				Ecosystem: m.Ecosystem,
				Manifest:  m.Path,
				Version:   m.Version,
				Message: fmt.Sprintf(
					"CHANGELOG.md has no Unreleased section and its top-most entry (%s) doesn't match %s's version (%s); the changelog may be behind",
					entries[0].Version, m.Path, m.Version,
				),
			})
		}
	}
	return findings
}
