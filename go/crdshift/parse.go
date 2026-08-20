package main

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// SchemaNode is a minimal representation of an OpenAPI v3 schema node —
// only the fields crdshift's rules actually need.
type SchemaNode struct {
	Type       string                 `yaml:"type"`
	Properties map[string]*SchemaNode `yaml:"properties"`
	Required   []string               `yaml:"required"`
	Default    interface{}            `yaml:"default"`
}

// CRDVersion is one entry in a CRD manifest's spec.versions[] list.
type CRDVersion struct {
	Name   string `yaml:"name"`
	Schema struct {
		OpenAPIV3Schema *SchemaNode `yaml:"openAPIV3Schema"`
	} `yaml:"schema"`
}

// CRDManifest is the subset of a CustomResourceDefinition manifest crdshift reads.
type CRDManifest struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Spec struct {
		Versions []CRDVersion `yaml:"versions"`
	} `yaml:"spec"`
}

// ParseCRDManifest parses a CRD manifest YAML document into a CRDManifest.
func ParseCRDManifest(data []byte) (*CRDManifest, error) {
	var manifest CRDManifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parsing CRD manifest: %w", err)
	}
	return &manifest, nil
}
