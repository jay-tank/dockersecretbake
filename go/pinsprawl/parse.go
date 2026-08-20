package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ProviderPin is one provider declaration found inside a module's
// required_providers block.
type ProviderPin struct {
	Module   string // directory (relative) containing the .tf file
	File     string // relative file path
	Name     string // local provider name, e.g. "aws"
	Source   string // e.g. "hashicorp/aws" (empty if not declared)
	Version  string // raw version constraint string (empty if not declared)
	HasEntry bool   // true if a version key was present at all
}

// ModuleInfo captures top-level terraform{} block facts for one module.
type ModuleInfo struct {
	Module          string
	File            string
	RequiredVersion string
}

// ScanResult is everything extracted from a repo scan.
type ScanResult struct {
	Pins    []ProviderPin
	Modules []ModuleInfo
}

var (
	terraformBlockStartRe    = regexp.MustCompile(`terraform\s*\{`)
	requiredProvidersStartRe = regexp.MustCompile(`required_providers\s*\{`)
	requiredVersionLineRe    = regexp.MustCompile(`required_version\s*=\s*"([^"]*)"`)
	providerEntryRe          = regexp.MustCompile(`(?s)(\w+)\s*=\s*\{([^}]*)\}`)
	sourceLineRe             = regexp.MustCompile(`source\s*=\s*"([^"]*)"`)
	versionLineRe            = regexp.MustCompile(`version\s*=\s*"([^"]*)"`)
)

// extractBlock returns the content between the matching braces that start
// at the '{' found by loc (loc[1]-1 must be the index right after '{'),
// handling nested braces.
func extractBlock(s string, openIdx int) (string, bool) {
	depth := 1
	for i := openIdx; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[openIdx:i], true
			}
		}
	}
	return "", false
}

// ScanDir walks root recursively, parsing every .tf file for
// required_providers entries and required_version pins. Each immediate
// directory containing at least one .tf file is treated as a "module".
func ScanDir(root string) (*ScanResult, error) {
	res := &ScanResult{}

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			base := d.Name()
			if base == ".git" || base == ".terraform" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".tf") {
			return nil
		}
		data, ferr := os.ReadFile(path)
		if ferr != nil {
			return ferr
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			rel = path
		}
		moduleDir := filepath.Dir(rel)

		pins, modInfo := parseFile(string(data), moduleDir, rel)
		res.Pins = append(res.Pins, pins...)
		if modInfo != nil {
			res.Modules = append(res.Modules, *modInfo)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(res.Pins, func(i, j int) bool {
		if res.Pins[i].Module != res.Pins[j].Module {
			return res.Pins[i].Module < res.Pins[j].Module
		}
		return res.Pins[i].Name < res.Pins[j].Name
	})
	sort.Slice(res.Modules, func(i, j int) bool {
		return res.Modules[i].Module < res.Modules[j].Module
	})

	return res, nil
}

func parseFile(content, moduleDir, relPath string) ([]ProviderPin, *ModuleInfo) {
	var pins []ProviderPin
	var modInfo *ModuleInfo

	tfLoc := terraformBlockStartRe.FindStringIndex(content)
	if tfLoc == nil {
		return pins, nil
	}
	block, ok := extractBlock(content, tfLoc[1])
	if !ok {
		return pins, nil
	}

	if rv := requiredVersionLineRe.FindStringSubmatch(block); rv != nil {
		modInfo = &ModuleInfo{Module: moduleDir, File: relPath, RequiredVersion: rv[1]}
	}

	rpLoc := requiredProvidersStartRe.FindStringIndex(block)
	if rpLoc == nil {
		return pins, modInfo
	}
	body, ok := extractBlock(block, rpLoc[1])
	if !ok {
		return pins, modInfo
	}

	entries := providerEntryRe.FindAllStringSubmatch(body, -1)
	for _, e := range entries {
		name := e[1]
		inner := e[2]
		pin := ProviderPin{Module: moduleDir, File: relPath, Name: name}
		if s := sourceLineRe.FindStringSubmatch(inner); s != nil {
			pin.Source = s[1]
		}
		if v := versionLineRe.FindStringSubmatch(inner); v != nil {
			pin.Version = v[1]
			pin.HasEntry = true
		}
		pins = append(pins, pin)
	}

	return pins, modInfo
}
