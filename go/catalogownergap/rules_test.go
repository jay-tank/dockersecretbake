package main

import "testing"

func hasCode(findings []Finding, code string) bool {
	for _, f := range findings {
		if f.Code == code {
			return true
		}
	}
	return false
}

func TestCheckEntity_WellFormed(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: billing-service
spec:
  type: service
  lifecycle: production
  owner: group:default/billing-team
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckEntity(e, "catalog-info.yaml")
	if len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckEntity_PlaceholderOwner(t *testing.T) {
	for _, owner := range []string{"TODO", "unknown", "team-placeholder", "", "Unknown"} {
		data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: x
spec:
  type: service
  lifecycle: production
  owner: "` + owner + `"
`)
		e, err := ParseEntity(data)
		if err != nil {
			t.Fatal(err)
		}
		findings := CheckEntity(e, "catalog-info.yaml")
		if !hasCode(findings, "CO001") {
			t.Errorf("owner %q: expected CO001, got %+v", owner, findings)
		}
	}
}

func TestCheckEntity_NoOwnerField(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: x
spec:
  type: service
  lifecycle: production
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckEntity(e, "catalog-info.yaml")
	if !hasCode(findings, "CO001") {
		t.Errorf("expected CO001, got %+v", findings)
	}
}

func TestCheckEntity_MissingRequiredFields(t *testing.T) {
	data := []byte(`
metadata:
  name: x
spec:
  owner: group:default/a
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckEntity(e, "catalog-info.yaml")
	count := 0
	for _, f := range findings {
		if f.Code == "CO002" {
			count++
		}
	}
	if count != 2 { // missing apiVersion and kind
		t.Errorf("expected 2 CO002 findings, got %d: %+v", count, findings)
	}
}

func TestCheckEntity_ComponentMissingTypeAndLifecycle(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: x
spec:
  owner: group:default/a
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckEntity(e, "catalog-info.yaml")
	if !hasCode(findings, "CO003") {
		t.Errorf("expected CO003, got %+v", findings)
	}
	if !hasCode(findings, "CO004") {
		t.Errorf("expected CO004, got %+v", findings)
	}
}

func TestCheckEntity_NonStandardLifecycle(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: x
spec:
  owner: group:default/a
  type: service
  lifecycle: beta
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckEntity(e, "catalog-info.yaml")
	if !hasCode(findings, "CO004") {
		t.Errorf("expected CO004, got %+v", findings)
	}
}

func TestCheckEntity_NonComponentSkipsCO003CO004(t *testing.T) {
	data := []byte(`
apiVersion: backstage.io/v1alpha1
kind: API
metadata:
  name: x
spec:
  owner: group:default/a
`)
	e, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckEntity(e, "catalog-info.yaml")
	if hasCode(findings, "CO003") || hasCode(findings, "CO004") {
		t.Errorf("expected no CO003/CO004 for non-Component kind, got %+v", findings)
	}
}
