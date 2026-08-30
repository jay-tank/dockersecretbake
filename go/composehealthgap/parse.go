package main

import (
	"errors"
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"
)

// DependsOnCondition is the Compose long-form depends_on condition value.
type DependsOnCondition string

const (
	// ConditionStarted is Compose's default condition — used both when a
	// dependency is written in short-form (depends_on: [a]) and when
	// long-form explicitly says `condition: service_started`. It only waits
	// for the dependency's container process to start, not for it to be
	// ready.
	ConditionStarted DependsOnCondition = "service_started"
	// ConditionHealthy waits for the dependency's healthcheck to report
	// healthy before starting the dependent service.
	ConditionHealthy DependsOnCondition = "service_healthy"
	// ConditionCompletedSuccessfully waits for the dependency's container to
	// run to completion with exit code 0 — used for one-shot init/migration
	// containers, not long-running services, but still doesn't wait on a
	// healthcheck.
	ConditionCompletedSuccessfully DependsOnCondition = "service_completed_successfully"
)

// Dependency is one entry in a service's depends_on, normalized from either
// the short-form list syntax or the long-form map syntax.
type Dependency struct {
	Name      string
	Condition DependsOnCondition
	// ShortForm records whether this entry came from the short-form list
	// syntax (depends_on: [a]) rather than an explicit long-form condition,
	// purely for reporting/wording purposes — both mean ConditionStarted.
	ShortForm bool
}

// Service is one entry under the compose file's top-level `services:` map.
type Service struct {
	Name           string
	Image          string
	HasHealthcheck bool
	DependsOn      []Dependency
}

// Compose is the subset of a Docker Compose file composehealthgap cares
// about: every service's name, image, healthcheck presence, and depends_on.
type Compose struct {
	Services []Service
}

// rawHealthcheck mirrors the healthcheck block's shape. Only Disable is
// actually inspected: any other populated field (or an entirely present but
// empty block, i.e. `healthcheck: {}`) counts as an active healthcheck.
type rawHealthcheck struct {
	Disable bool `yaml:"disable"`
}

// rawDependsOnEntry is the long-form depends_on map value.
type rawDependsOnEntry struct {
	Condition string `yaml:"condition"`
}

// rawService mirrors the fields of one services.<name> entry that
// composehealthgap needs. DependsOn is decoded twice, in two shapes, because
// Compose's YAML schema allows depends_on to be either a plain list of
// strings or a map of name -> {condition}; yaml.v3 can't natively decode
// "could be either shape" into one Go field, so both are decoded via a
// custom UnmarshalYAML on rawDependsOn below.
type rawService struct {
	Image       string          `yaml:"image"`
	Healthcheck *rawHealthcheck `yaml:"healthcheck"`
	DependsOn   rawDependsOn    `yaml:"depends_on"`
}

// rawDependsOn normalizes both depends_on YAML shapes into a single ordered
// list of Dependency. Ordering follows map/list iteration in the source
// document via yaml.Node, so output is deterministic and matches file order.
type rawDependsOn struct {
	entries []Dependency
}

func (d *rawDependsOn) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.SequenceNode:
		// Short-form: depends_on: [a, b]
		for _, item := range node.Content {
			var name string
			if err := item.Decode(&name); err != nil {
				return fmt.Errorf("depends_on list entry: %w", err)
			}
			d.entries = append(d.entries, Dependency{
				Name:      name,
				Condition: ConditionStarted,
				ShortForm: true,
			})
		}
		return nil
	case yaml.MappingNode:
		// Long-form: depends_on: { a: {condition: service_healthy}, b: {} }
		for i := 0; i+1 < len(node.Content); i += 2 {
			nameNode := node.Content[i]
			valNode := node.Content[i+1]

			var entry rawDependsOnEntry
			if err := valNode.Decode(&entry); err != nil {
				return fmt.Errorf("depends_on entry %q: %w", nameNode.Value, err)
			}
			cond := DependsOnCondition(entry.Condition)
			if cond == "" {
				cond = ConditionStarted
			}
			d.entries = append(d.entries, Dependency{
				Name:      nameNode.Value,
				Condition: cond,
			})
		}
		return nil
	case 0:
		// depends_on omitted entirely.
		return nil
	default:
		return fmt.Errorf("depends_on: unsupported YAML shape (expected a list or a map)")
	}
}

// rawCompose is the top-level document shape: only `services:` is read;
// everything else (networks, volumes, top-level configs/secrets, version) is
// ignored.
type rawCompose struct {
	Services map[string]rawService `yaml:"services"`
}

// ParseCompose parses a single Docker Compose YAML document's bytes into a
// Compose. It returns an error if the YAML is invalid or if the document has
// no top-level `services:` key at all (an empty `services: {}` is valid and
// yields zero Service entries, not an error).
func ParseCompose(data []byte) (*Compose, error) {
	var raw rawCompose
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing compose file: %w", err)
	}
	if raw.Services == nil {
		return nil, errors.New("compose file has no top-level 'services:' key")
	}

	names := make([]string, 0, len(raw.Services))
	for name := range raw.Services {
		names = append(names, name)
	}
	sort.Strings(names)

	c := &Compose{}
	for _, name := range names {
		rs := raw.Services[name]

		hasHealthcheck := rs.Healthcheck != nil && !rs.Healthcheck.Disable

		c.Services = append(c.Services, Service{
			Name:           name,
			Image:          rs.Image,
			HasHealthcheck: hasHealthcheck,
			DependsOn:      rs.DependsOn.entries,
		})
	}

	return c, nil
}
