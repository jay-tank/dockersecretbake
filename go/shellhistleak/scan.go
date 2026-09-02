package main

import (
	"os"
)

// ScanFile reads a single history file at path, detects its format (unless
// forceFormat is non-empty), parses it into commands, and returns every
// Finding across all its lines.
func ScanFile(path string, forceFormat HistoryFormat) ([]Finding, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	content := string(data)

	format := forceFormat
	if format == "" {
		format = DetectFormat(path, content)
	}

	lines := ParseHistory(format, content)

	var findings []Finding
	for _, hl := range lines {
		for _, d := range DetectLine(hl.Command) {
			findings = append(findings, newFinding(path, format, hl, d))
		}
	}
	return findings, nil
}

// ScanFiles scans multiple history files and concatenates their findings.
func ScanFiles(paths []string, forceFormat HistoryFormat) ([]Finding, error) {
	var all []Finding
	for _, p := range paths {
		findings, err := ScanFile(p, forceFormat)
		if err != nil {
			return nil, err
		}
		all = append(all, findings...)
	}
	return all, nil
}
