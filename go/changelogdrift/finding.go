package main

// Severity is the impact level of a Finding.
type Severity string

const (
	// Blocker findings cause a non-zero exit by default.
	Blocker Severity = "blocker"
	// Warning findings are reported but do not fail the run unless --strict
	// is passed.
	Warning Severity = "warning"
)

// Finding describes one detected changelog drift issue.
type Finding struct {
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	Ecosystem string   `json:"ecosystem"`
	Manifest  string   `json:"manifest"`
	Version   string   `json:"version"`
	Message   string   `json:"message"`
}

const (
	// CD001 fires when the manifest's current version has no matching
	// heading anywhere in CHANGELOG.md.
	CD001 = "CD001"
	// CD002 fires when CHANGELOG.md has no Unreleased section and its
	// top-most dated entry's version doesn't match the manifest version.
	CD002 = "CD002"
)
