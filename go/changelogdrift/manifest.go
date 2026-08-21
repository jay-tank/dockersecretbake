package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// Manifest describes a single package manifest found in a directory, along
// with the version it declares.
type Manifest struct {
	// Ecosystem is a short label: "npm", "python", or "rust".
	Ecosystem string
	// Path is the manifest file name (e.g. "package.json").
	Path string
	// Version is the raw version string found in the manifest (no leading "v").
	Version string
}

// manifestLoaders maps a filename to the function that extracts its version.
var manifestLoaders = []struct {
	filename  string
	ecosystem string
	parse     func([]byte) (string, error)
}{
	{"package.json", "npm", parsePackageJSON},
	{"pyproject.toml", "python", parsePyprojectTOML},
	{"Cargo.toml", "rust", parseCargoTOML},
}

// FindManifests scans dir for the manifest files changelogdrift understands
// and returns one Manifest per file that both exists and declares a version.
// It does not error on missing files; it only errors on files that exist but
// cannot be parsed.
func FindManifests(dir string) ([]Manifest, error) {
	var found []Manifest
	for _, loader := range manifestLoaders {
		p := filepath.Join(dir, loader.filename)
		data, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("reading %s: %w", loader.filename, err)
		}
		version, err := loader.parse(data)
		if err != nil {
			return nil, fmt.Errorf("parsing %s: %w", loader.filename, err)
		}
		if version == "" {
			continue
		}
		found = append(found, Manifest{
			Ecosystem: loader.ecosystem,
			Path:      loader.filename,
			Version:   version,
		})
	}
	return found, nil
}

type packageJSON struct {
	Version string `json:"version"`
}

func parsePackageJSON(data []byte) (string, error) {
	var p packageJSON
	if err := json.Unmarshal(data, &p); err != nil {
		return "", err
	}
	return p.Version, nil
}

// tomlVersionRe matches a `version = "1.2.3"` (or single-quoted) assignment
// line, ignoring leading whitespace. It is intentionally a line-oriented
// regex rather than a full TOML parser: changelogdrift only needs the
// version field, and a minimal regex keeps the tool dependency-free.
var tomlVersionRe = regexp.MustCompile(`(?m)^\s*version\s*=\s*["']([^"']+)["']\s*$`)

// tomlSectionRe matches a `[section.name]` table header line.
var tomlSectionRe = regexp.MustCompile(`(?m)^\s*\[([^\]]+)\]\s*$`)

// parsePyprojectTOML extracts the version from a pyproject.toml file. It
// supports both PEP 621 (`[project]` table) and Poetry (`[tool.poetry]`
// table) layouts, preferring `[project]` if both are present.
func parsePyprojectTOML(data []byte) (string, error) {
	v, ok := versionInSection(string(data), "project")
	if ok {
		return v, nil
	}
	v, ok = versionInSection(string(data), "tool.poetry")
	if ok {
		return v, nil
	}
	return "", nil
}

// parseCargoTOML extracts the version from a Cargo.toml's [package] table.
func parseCargoTOML(data []byte) (string, error) {
	v, ok := versionInSection(string(data), "package")
	if ok {
		return v, nil
	}
	return "", nil
}

// versionInSection returns the value of a `version = "..."` line that
// appears within the named top-level TOML table, before the next table
// header (or end of file). It is a pragmatic line scanner, not a full TOML
// parser: nested inline tables or arrays-of-tables with a "version" key of
// their own are out of scope for v0.1.
func versionInSection(content, section string) (string, bool) {
	sections := tomlSectionRe.FindAllStringSubmatchIndex(content, -1)
	for i, m := range sections {
		name := content[m[2]:m[3]]
		if name != section {
			continue
		}
		start := m[1]
		end := len(content)
		if i+1 < len(sections) {
			end = sections[i+1][0]
		}
		body := content[start:end]
		vm := tomlVersionRe.FindStringSubmatch(body)
		if vm != nil {
			return vm[1], true
		}
		return "", false
	}
	return "", false
}
