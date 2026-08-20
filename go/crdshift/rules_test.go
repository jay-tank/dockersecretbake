package main

import "testing"

func findFinding(t *testing.T, findings []Finding, code string) Finding {
	t.Helper()
	for _, f := range findings {
		if f.Code == code {
			return f
		}
	}
	t.Fatalf("no finding with code %q found in %+v", code, findings)
	return Finding{}
}

func TestApplyRules_CS001_fieldRemoved(t *testing.T) {
	changes := []FieldChange{{Path: "color", Kind: FieldRemoved, OldType: "string"}}

	findings := ApplyRules(changes, "v1", "v2")

	f := findFinding(t, findings, "CS001")
	if f.Severity != Blocker {
		t.Errorf("Severity = %q, want %q", f.Severity, Blocker)
	}
	if f.Path != "color" {
		t.Errorf("Path = %q, want %q", f.Path, "color")
	}
}

func TestApplyRules_CS002_requiredNoDefault(t *testing.T) {
	changes := []FieldChange{{Path: "replicas", Kind: FieldRequiredAdded, HasDefault: false}}

	findings := ApplyRules(changes, "v1", "v2")

	findFinding(t, findings, "CS002")
}

func TestApplyRules_CS002_requiredWithDefault_notFlagged(t *testing.T) {
	changes := []FieldChange{{Path: "replicas", Kind: FieldRequiredAdded, HasDefault: true}}

	findings := ApplyRules(changes, "v1", "v2")

	for _, f := range findings {
		if f.Code == "CS002" {
			t.Errorf("expected no CS002 finding when a default is set, got %+v", f)
		}
	}
}

func TestApplyRules_CS003_typeChanged(t *testing.T) {
	changes := []FieldChange{{Path: "size", Kind: FieldTypeChanged, OldType: "integer", NewType: "string"}}

	findings := ApplyRules(changes, "v1", "v2")

	findFinding(t, findings, "CS003")
}

func TestApplyRules_addedField_notFlagged(t *testing.T) {
	changes := []FieldChange{{Path: "color", Kind: FieldAdded, NewType: "string"}}

	findings := ApplyRules(changes, "v1", "v2")

	if len(findings) != 0 {
		t.Errorf("got %d findings for a plain optional field addition, want 0: %+v", len(findings), findings)
	}
}
