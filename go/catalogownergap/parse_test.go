package main

import "testing"

func TestParseEntity_Basic(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: foo
spec:
  owner: group:default/team-a
  type: service
  lifecycle: production
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.APIVersion != "backstage.io/v1alpha1" {
		t.Errorf("apiVersion = %q", e.APIVersion)
	}
	if e.Kind != "Component" {
		t.Errorf("kind = %q", e.Kind)
	}
	if e.Metadata.Name != "foo" {
		t.Errorf("metadata.name = %q", e.Metadata.Name)
	}
	if e.Spec.Owner != "group:default/team-a" {
		t.Errorf("spec.owner = %q", e.Spec.Owner)
	}
	if !e.hasField("spec.owner") {
		t.Error("hasField(spec.owner) = false, want true")
	}
}

func TestParseEntity_MissingFields(t *testing.T) {
	data := []byte(`
kind: Component
metadata:
  name: foo
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.hasField("apiVersion") {
		t.Error("hasField(apiVersion) = true, want false")
	}
	if e.hasField("spec.owner") {
		t.Error("hasField(spec.owner) = true, want false")
	}
}

func TestParseEntities_MultiDoc(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: a
spec:
  owner: group:default/a
---
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: b
spec:
  owner: group:default/b
`)
	entities, err := ParseEntities(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entities) != 2 {
		t.Fatalf("len(entities) = %d, want 2", len(entities))
	}
	if entities[0].Metadata.Name != "a" || entities[1].Metadata.Name != "b" {
		t.Errorf("unexpected names: %q, %q", entities[0].Metadata.Name, entities[1].Metadata.Name)
	}
}

func TestHasIgnoreComment(t *testing.T) {
	data := []byte("kind: Component\n# catalogownergap:ignore\nmetadata:\n  name: x\n")
	if !hasIgnoreComment(data) {
		t.Error("expected ignore comment to be detected")
	}
	if hasIgnoreComment([]byte("kind: Component\n")) {
		t.Error("expected no ignore comment")
	}
}
