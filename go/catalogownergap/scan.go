package main

import (
	"os"
	"path/filepath"
	"strings"
)

// packageManifests are the files that, alongside a Dockerfile, make
// CO005's heuristic consider a directory an independent deployable service.
var packageManifests = []string{"package.json", "go.mod", "pyproject.toml", "pom.xml"}

// ScanResult holds everything found while walking a repo tree.
type ScanResult struct {
	Findings         []Finding
	CatalogFileCount int
}

// ScanRepo walks root looking for catalog-info.yaml files (checking each
// against CO001-CO004) and for service-shaped directories with no
// catalog-info.yaml anywhere in their ancestry (CO005).
func ScanRepo(root string) (*ScanResult, error) {
	ignoreDirs, err := loadIgnoreDirs(root)
	if err != nil {
		return nil, err
	}

	result := &ScanResult{}
	var catalogDirs []string // directories (relative to root) that contain a catalog-info.yaml

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}
		if d.IsDir() {
			if isIgnoredDir(rel, ignoreDirs) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "catalog-info.yaml" && d.Name() != "catalog-info.yml" {
			return nil
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if hasIgnoreComment(data) {
			catalogDirs = append(catalogDirs, filepath.Dir(rel))
			return nil
		}

		entities, parseErr := ParseEntities(data)
		if parseErr != nil {
			result.Findings = append(result.Findings, Finding{
				Code:     "CO002",
				Severity: Blocker,
				Path:     rel,
				Message:  "could not parse as YAML: " + parseErr.Error(),
			})
			catalogDirs = append(catalogDirs, filepath.Dir(rel))
			return nil
		}

		result.CatalogFileCount++
		catalogDirs = append(catalogDirs, filepath.Dir(rel))
		for _, e := range entities {
			result.Findings = append(result.Findings, CheckEntity(e, rel)...)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	co005 := checkMissingCatalog(root, catalogDirs, ignoreDirs)
	result.Findings = append(result.Findings, co005...)

	return result, nil
}

// checkMissingCatalog implements CO005: find directories that look like an
// independently deployable service (Dockerfile + a recognizable package
// manifest) with no catalog-info.yaml in that directory or any ancestor up
// to root.
func checkMissingCatalog(root string, catalogDirs []string, ignoreDirs map[string]bool) []Finding {
	catalogSet := make(map[string]bool, len(catalogDirs))
	for _, d := range catalogDirs {
		catalogSet[filepath.ToSlash(d)] = true
	}

	var findings []Finding
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}
		if isIgnoredDir(rel, ignoreDirs) {
			return filepath.SkipDir
		}

		entries, readErr := os.ReadDir(path)
		if readErr != nil {
			return nil
		}
		hasDockerfile := false
		hasManifest := false
		for _, ent := range entries {
			if ent.IsDir() {
				continue
			}
			if ent.Name() == "Dockerfile" {
				hasDockerfile = true
			}
			for _, m := range packageManifests {
				if ent.Name() == m {
					hasManifest = true
				}
			}
		}
		if !hasDockerfile || !hasManifest {
			return nil
		}

		if hasCatalogInAncestry(rel, catalogSet) {
			return nil
		}

		findings = append(findings, Finding{
			Code:     "CO005",
			Severity: Warn,
			Path:     rel,
			Message:  "directory looks like an independently deployable service (Dockerfile + package manifest) but has no catalog-info.yaml in it or any parent directory — low-confidence heuristic, verify before acting",
		})
		return nil
	})
	return findings
}

// hasCatalogInAncestry reports whether rel (or any of its ancestors, up to
// and including root i.e. ".") appears in catalogSet.
func hasCatalogInAncestry(rel string, catalogSet map[string]bool) bool {
	cur := filepath.ToSlash(rel)
	for {
		if catalogSet[cur] {
			return true
		}
		if cur == "." || cur == "" {
			return false
		}
		parent := filepath.ToSlash(filepath.Dir(cur))
		if parent == cur {
			return false
		}
		cur = parent
	}
}

// loadIgnoreDirs reads a .catalogownergapignore file at repo root, if
// present: one directory-relative-path-prefix per line, blank lines and
// "#" comments ignored.
func loadIgnoreDirs(root string) (map[string]bool, error) {
	ignore := map[string]bool{}
	data, err := os.ReadFile(filepath.Join(root, ".catalogownergapignore"))
	if err != nil {
		if os.IsNotExist(err) {
			return ignore, nil
		}
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ignore[filepath.ToSlash(strings.TrimSuffix(line, "/"))] = true
	}
	return ignore, nil
}

func isIgnoredDir(rel string, ignoreDirs map[string]bool) bool {
	rel = filepath.ToSlash(rel)
	if rel == "." {
		return false
	}
	base := filepath.Base(rel)
	if base == ".git" || base == "node_modules" || base == "vendor" {
		return true
	}
	return ignoreDirs[rel]
}
