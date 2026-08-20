package main

import (
	"os"
	"testing"
)

func TestParseCRDManifest_extractsVersionsAndSchema(t *testing.T) {
	data, err := os.ReadFile("testdata/minimal.yaml")
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}

	manifest, err := ParseCRDManifest(data)
	if err != nil {
		t.Fatalf("ParseCRDManifest: %v", err)
	}

	if manifest.Metadata.Name != "widgets.example.com" {
		t.Errorf("Metadata.Name = %q, want %q", manifest.Metadata.Name, "widgets.example.com")
	}

	if len(manifest.Spec.Versions) != 1 {
		t.Fatalf("len(Versions) = %d, want 1", len(manifest.Spec.Versions))
	}

	v1 := manifest.Spec.Versions[0]
	if v1.Name != "v1" {
		t.Errorf("Versions[0].Name = %q, want %q", v1.Name, "v1")
	}

	schema := v1.Schema.OpenAPIV3Schema
	if schema == nil {
		t.Fatal("Versions[0].Schema.OpenAPIV3Schema is nil")
	}
	if schema.Type != "object" {
		t.Errorf("root schema Type = %q, want %q", schema.Type, "object")
	}

	specNode, ok := schema.Properties["spec"]
	if !ok {
		t.Fatal("root schema has no 'spec' property")
	}
	sizeNode, ok := specNode.Properties["size"]
	if !ok {
		t.Fatal("spec schema has no 'size' property")
	}
	if sizeNode.Type != "integer" {
		t.Errorf("spec.size Type = %q, want %q", sizeNode.Type, "integer")
	}
	if len(specNode.Required) != 1 || specNode.Required[0] != "size" {
		t.Errorf("spec.Required = %v, want [\"size\"]", specNode.Required)
	}
}

func TestParseCRDManifest_invalidYAML(t *testing.T) {
	_, err := ParseCRDManifest([]byte("not: [valid: yaml: at: all"))
	if err == nil {
		t.Fatal("expected an error for invalid YAML, got nil")
	}
}
