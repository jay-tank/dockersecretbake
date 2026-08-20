package main

import (
	"os"
	"testing"
)

func mustParse(t *testing.T, path string) *Manifest {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	m, err := ParseManifests(data)
	if err != nil {
		t.Fatalf("parsing %s: %v", path, err)
	}
	return m
}

func TestParseManifests_Clean(t *testing.T) {
	m := mustParse(t, "testdata/clean.yaml")

	if len(m.Workloads) != 1 {
		t.Fatalf("expected 1 workload, got %d", len(m.Workloads))
	}
	if m.Workloads[0].Namespace != "checkout" || m.Workloads[0].Labels["app"] != "api" {
		t.Errorf("unexpected workload: %+v", m.Workloads[0])
	}
	if len(m.Services) != 1 || m.Services[0].Selector["app"] != "api" {
		t.Errorf("unexpected services: %+v", m.Services)
	}
	if len(m.NetworkPolicies) != 1 || m.NetworkPolicies[0].PodSel.MatchLabels["app"] != "api" {
		t.Errorf("unexpected policies: %+v", m.NetworkPolicies)
	}
}

func TestParseManifests_IgnoresUnknownKinds(t *testing.T) {
	data := []byte(`
apiVersion: v1
kind: ConfigMap
metadata:
  name: cfg
  namespace: checkout
data:
  key: value
`)
	m, err := ParseManifests(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Workloads) != 0 || len(m.Services) != 0 || len(m.NetworkPolicies) != 0 {
		t.Errorf("expected nothing parsed, got %+v", m)
	}
}

func TestParseManifests_DefaultsNamespace(t *testing.T) {
	data := []byte(`
apiVersion: v1
kind: Pod
metadata:
  name: standalone
  labels:
    app: x
`)
	m, err := ParseManifests(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Workloads) != 1 || m.Workloads[0].Namespace != "default" {
		t.Fatalf("expected default namespace, got %+v", m.Workloads)
	}
}

func TestParseManifests_EmptyInput(t *testing.T) {
	m, err := ParseManifests([]byte(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Workloads)+len(m.Services)+len(m.NetworkPolicies) != 0 {
		t.Errorf("expected empty manifest, got %+v", m)
	}
}

func TestParseManifests_InvalidYAML(t *testing.T) {
	_, err := ParseManifests([]byte("kind: [unterminated"))
	if err == nil {
		t.Fatal("expected an error for invalid YAML")
	}
}
