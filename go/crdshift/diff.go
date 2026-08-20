package main

// ChangeKind identifies the shape of a single field-level schema change.
type ChangeKind string

const (
	FieldAdded         ChangeKind = "added"
	FieldRemoved       ChangeKind = "removed"
	FieldTypeChanged   ChangeKind = "type-changed"
	FieldRequiredAdded ChangeKind = "required-added"
)

// FieldChange is one raw, domain-agnostic difference between two schema
// versions at a given field path. rules.go decides which of these are unsafe.
type FieldChange struct {
	Path       string
	Kind       ChangeKind
	OldType    string
	NewType    string
	HasDefault bool // only meaningful for FieldRequiredAdded
}

// DiffSchemas walks two schema trees and returns every field-level
// difference between them, with paths in dot notation (e.g. "spec.size").
func DiffSchemas(oldNode, newNode *SchemaNode) []FieldChange {
	var changes []FieldChange
	diffNode("", oldNode, newNode, &changes)
	return changes
}

func toSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}

func diffNode(path string, oldNode, newNode *SchemaNode, changes *[]FieldChange) {
	if oldNode == nil && newNode == nil {
		return
	}
	if oldNode == nil {
		*changes = append(*changes, FieldChange{Path: path, Kind: FieldAdded, NewType: newNode.Type})
		return
	}
	if newNode == nil {
		*changes = append(*changes, FieldChange{Path: path, Kind: FieldRemoved, OldType: oldNode.Type})
		return
	}
	if oldNode.Type != "" && newNode.Type != "" && oldNode.Type != newNode.Type {
		*changes = append(*changes, FieldChange{
			Path: path, Kind: FieldTypeChanged, OldType: oldNode.Type, NewType: newNode.Type,
		})
		return // a type change makes deeper comparison meaningless
	}

	oldRequired := toSet(oldNode.Required)
	newRequired := toSet(newNode.Required)

	allKeys := make(map[string]bool)
	for k := range oldNode.Properties {
		allKeys[k] = true
	}
	for k := range newNode.Properties {
		allKeys[k] = true
	}

	for key := range allKeys {
		childPath := key
		if path != "" {
			childPath = path + "." + key
		}
		var oldChild, newChild *SchemaNode
		if oldNode.Properties != nil {
			oldChild = oldNode.Properties[key]
		}
		if newNode.Properties != nil {
			newChild = newNode.Properties[key]
		}

		diffNode(childPath, oldChild, newChild, changes)

		if newRequired[key] && !oldRequired[key] {
			hasDefault := newChild != nil && newChild.Default != nil
			*changes = append(*changes, FieldChange{
				Path: childPath, Kind: FieldRequiredAdded, HasDefault: hasDefault,
			})
		}
	}
}
