package main

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Entity is the subset of a Backstage catalog-info.yaml entity that
// catalogownergap's rules need. Unknown fields are ignored.
type Entity struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Spec struct {
		Owner     string `yaml:"owner"`
		Type      string `yaml:"type"`
		Lifecycle string `yaml:"lifecycle"`
	} `yaml:"spec"`

	// raw holds the decoded generic map so presence checks (as opposed to
	// zero-value checks) can distinguish "field absent" from "field present
	// but empty" where that distinction matters.
	raw map[string]interface{}
}

// ParseEntity parses one catalog-info.yaml document. Backstage allows a
// single file to hold multiple YAML documents separated by "---"; callers
// use ParseEntities for that case.
func ParseEntity(data []byte) (*Entity, error) {
	var e Entity
	if err := yaml.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("parsing entity: %w", err)
	}

	var raw map[string]interface{}
	// Best-effort: if this fails (e.g. empty doc) raw stays nil, which is
	// treated as "no fields present" by hasField.
	_ = yaml.Unmarshal(data, &raw)
	e.raw = raw

	return &e, nil
}

// ParseEntities splits a multi-document catalog-info.yaml file and parses
// each document. Empty documents (trailing "---") are skipped.
func ParseEntities(data []byte) ([]*Entity, error) {
	var entities []*Entity
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	for {
		var raw map[string]interface{}
		err := dec.Decode(&raw)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return entities, fmt.Errorf("parsing entity document: %w", err)
		}
		if raw == nil {
			continue
		}
		reencoded, err := yaml.Marshal(raw)
		if err != nil {
			return entities, fmt.Errorf("re-encoding entity document: %w", err)
		}
		var e Entity
		if err := yaml.Unmarshal(reencoded, &e); err != nil {
			return entities, fmt.Errorf("parsing entity document: %w", err)
		}
		e.raw = raw
		entities = append(entities, &e)
	}
	return entities, nil
}

// hasField reports whether a top-level dotted path (e.g. "spec.owner") was
// actually present in the source YAML, as opposed to merely absent and
// therefore zero-valued after unmarshal.
func (e *Entity) hasField(path string) bool {
	if e.raw == nil {
		return false
	}
	parts := strings.Split(path, ".")
	cur := e.raw
	for i, p := range parts {
		v, ok := cur[p]
		if !ok {
			return false
		}
		if i == len(parts)-1 {
			return true
		}
		next, ok := v.(map[string]interface{})
		if !ok {
			return false
		}
		cur = next
	}
	return true
}

// ignoreComment reports whether the raw document text carries a
// "# catalogownergap:ignore" comment anywhere, which suppresses all findings
// for the entity(ies) parsed from that document.
func hasIgnoreComment(data []byte) bool {
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "catalogownergap:ignore") {
			return true
		}
	}
	return false
}
