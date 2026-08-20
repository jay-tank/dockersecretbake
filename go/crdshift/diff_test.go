package main

import "testing"

func findChange(t *testing.T, changes []FieldChange, path string, kind ChangeKind) FieldChange {
	t.Helper()
	for _, c := range changes {
		if c.Path == path && c.Kind == kind {
			return c
		}
	}
	t.Fatalf("no change found for path %q kind %q in %+v", path, kind, changes)
	return FieldChange{}
}

func TestDiffSchemas_fieldRemoved(t *testing.T) {
	oldSchema := &SchemaNode{
		Type: "object",
		Properties: map[string]*SchemaNode{
			"color": {Type: "string"},
		},
	}
	newSchema := &SchemaNode{Type: "object", Properties: map[string]*SchemaNode{}}

	changes := DiffSchemas(oldSchema, newSchema)

	findChange(t, changes, "color", FieldRemoved)
}

func TestDiffSchemas_typeChanged(t *testing.T) {
	oldSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
	}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "string"}},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	c := findChange(t, changes, "size", FieldTypeChanged)
	if c.OldType != "integer" || c.NewType != "string" {
		t.Errorf("got OldType=%q NewType=%q, want integer/string", c.OldType, c.NewType)
	}
}

func TestDiffSchemas_requiredAdded_noDefault(t *testing.T) {
	oldSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"replicas": {Type: "integer"}},
		Required:   []string{},
	}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"replicas": {Type: "integer"}},
		Required:   []string{"replicas"},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	c := findChange(t, changes, "replicas", FieldRequiredAdded)
	if c.HasDefault {
		t.Error("HasDefault = true, want false (no default was set)")
	}
}

func TestDiffSchemas_requiredAdded_withDefault_stillReported(t *testing.T) {
	// DiffSchemas reports the raw fact; whether a default makes it "safe"
	// is a rules.go concern, not diff.go's.
	oldSchema := &SchemaNode{Type: "object", Required: []string{}}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"replicas": {Type: "integer", Default: 1}},
		Required:   []string{"replicas"},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	c := findChange(t, changes, "replicas", FieldRequiredAdded)
	if !c.HasDefault {
		t.Error("HasDefault = false, want true (a default of 1 was set)")
	}
}

func TestDiffSchemas_nestedPathsUseDotNotation(t *testing.T) {
	oldSchema := &SchemaNode{
		Type: "object",
		Properties: map[string]*SchemaNode{
			"spec": {
				Type:       "object",
				Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
			},
		},
	}
	newSchema := &SchemaNode{
		Type: "object",
		Properties: map[string]*SchemaNode{
			"spec": {
				Type:       "object",
				Properties: map[string]*SchemaNode{"size": {Type: "string"}},
			},
		},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	findChange(t, changes, "spec.size", FieldTypeChanged)
}

func TestDiffSchemas_noChanges_producesNoFindings(t *testing.T) {
	oldSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
		Required:   []string{"size"},
	}
	newSchema := &SchemaNode{
		Type:       "object",
		Properties: map[string]*SchemaNode{"size": {Type: "integer"}},
		Required:   []string{"size"},
	}

	changes := DiffSchemas(oldSchema, newSchema)

	if len(changes) != 0 {
		t.Errorf("got %d changes, want 0: %+v", len(changes), changes)
	}
}
