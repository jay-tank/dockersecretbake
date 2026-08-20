package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadDirParsesMultiDocAndSkipsNonK8s(t *testing.T) {
	dir := t.TempDir()
	writeTemp(t, dir, "a.yaml", `
apiVersion: v1
kind: ConfigMap
metadata:
  name: cm1
  namespace: ns1
data:
  a: "1"
---
# no kind: should be skipped (e.g. a kustomization patch fragment)
justAField: true
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: cm2
data:
  b: "2"
`)
	writeTemp(t, dir, "ignored.txt", "not yaml")

	res, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 resources, got %d", len(res))
	}
	if res[0].Name != "cm1" || res[0].Namespace != "ns1" {
		t.Errorf("unexpected first resource: %+v", res[0])
	}
	if res[1].Name != "cm2" || res[1].Namespace != "" {
		t.Errorf("unexpected second resource: %+v", res[1])
	}
}

func TestCleanDocStripsNoiseFields(t *testing.T) {
	dir := t.TempDir()
	writeTemp(t, dir, "a.yaml", `
apiVersion: v1
kind: ConfigMap
metadata:
  name: cm1
  resourceVersion: "999"
  uid: abc-123
  creationTimestamp: "2026-01-01T00:00:00Z"
  annotations:
    kubectl.kubernetes.io/last-applied-configuration: "{}"
    keep-me: "yes"
status:
  phase: Active
data:
  a: "1"
`)
	res, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 resource, got %d", len(res))
	}
	if _, ok := res[0].Data["status"]; ok {
		t.Errorf("status should have been stripped")
	}
	meta := res[0].Data["metadata"].(map[string]interface{})
	for _, noisy := range []string{"resourceVersion", "uid", "creationTimestamp"} {
		if _, ok := meta[noisy]; ok {
			t.Errorf("%s should have been stripped from metadata", noisy)
		}
	}
	ann, ok := meta["annotations"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected annotations to remain (keep-me present)")
	}
	if _, ok := ann["kubectl.kubernetes.io/last-applied-configuration"]; ok {
		t.Errorf("last-applied-configuration annotation should have been stripped")
	}
	if _, ok := ann["keep-me"]; !ok {
		t.Errorf("keep-me annotation should have survived")
	}
}

func TestResourceKey(t *testing.T) {
	r := Resource{APIVersion: "apps/v1", Kind: "Deployment", Namespace: "payments", Name: "checkout"}
	if got, want := r.Key(), "apps/v1/Deployment/payments/checkout"; got != want {
		t.Errorf("Key() = %q, want %q", got, want)
	}
	r2 := Resource{APIVersion: "v1", Kind: "Namespace", Name: "payments"}
	if got, want := r2.Key(), "v1/Namespace/-/payments"; got != want {
		t.Errorf("Key() cluster-scoped = %q, want %q", got, want)
	}
}
