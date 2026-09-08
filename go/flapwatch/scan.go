package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// AlertRule is one entry under groups[].rules[] in a Prometheus rule file.
// Both alerting rules (`alert:`) and recording rules (`record:`) parse into
// this same shape; callers distinguish them by which field is non-empty.
type AlertRule struct {
	Alert       string            `yaml:"alert"`
	Record      string            `yaml:"record"`
	Expr        string            `yaml:"expr"`
	For         string            `yaml:"for"`
	Labels      map[string]string `yaml:"labels"`
	Annotations map[string]string `yaml:"annotations"`
}

// RuleGroup is one entry under groups[] in a Prometheus rule file.
type RuleGroup struct {
	Name  string      `yaml:"name"`
	Rules []AlertRule `yaml:"rules"`
}

// ruleFileYAML is the raw top-level YAML shape.
type ruleFileYAML struct {
	Groups []RuleGroup `yaml:"groups"`
}

// RuleFile is one parsed rule file, tagged with the path it came from.
type RuleFile struct {
	Path   string
	Groups []RuleGroup
}

// ParseRuleFile parses a single Prometheus alerting rule YAML file's bytes.
// A file with no top-level `groups:` key at all is treated as invalid input
// (usage error), distinct from a file that has `groups:` but zero alerting
// rules in it (which is a clean, zero-finding result).
func ParseRuleFile(path string, data []byte) (RuleFile, error) {
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return RuleFile{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	if _, ok := raw["groups"]; !ok {
		return RuleFile{}, fmt.Errorf("parsing %s: no top-level \"groups:\" key found", path)
	}

	var parsed ruleFileYAML
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return RuleFile{}, fmt.Errorf("parsing %s: %w", path, err)
	}

	return RuleFile{Path: path, Groups: parsed.Groups}, nil
}

// isYAMLFile reports whether path has a .yml or .yaml extension.
func isYAMLFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".yml" || ext == ".yaml"
}

// LoadRuleFiles resolves target (a single YAML file or a directory) into a
// sorted, deterministic list of parsed RuleFile values. A directory is
// walked recursively for .yml/.yaml files.
func LoadRuleFiles(target string) ([]RuleFile, error) {
	info, err := os.Stat(target)
	if err != nil {
		return nil, err
	}

	var paths []string
	if info.IsDir() {
		err := filepath.WalkDir(target, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if isYAMLFile(path) {
				paths = append(paths, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		paths = []string{target}
	}

	sort.Strings(paths)

	var files []RuleFile
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		rf, err := ParseRuleFile(p, data)
		if err != nil {
			return nil, err
		}
		files = append(files, rf)
	}
	return files, nil
}
