package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanRepo_MissingOwner(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "catalog-info.yaml"), `
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: x
spec:
  type: service
  lifecycle: production
  owner: TODO
`)
	result, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(result.Findings, "CO001") {
		t.Errorf("expected CO001, got %+v", result.Findings)
	}
	if result.CatalogFileCount != 1 {
		t.Errorf("CatalogFileCount = %d, want 1", result.CatalogFileCount)
	}
}

func TestScanRepo_IgnoreComment(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "catalog-info.yaml"), `
# catalogownergap:ignore
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: x
spec:
  owner: TODO
`)
	result, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 0 {
		t.Errorf("expected no findings due to ignore comment, got %+v", result.Findings)
	}
}

func TestScanRepo_CO005_OrphanService(t *testing.T) {
	dir := t.TempDir()
	svc := filepath.Join(dir, "payments-svc")
	writeFile(t, filepath.Join(svc, "Dockerfile"), "FROM alpine\n")
	writeFile(t, filepath.Join(svc, "go.mod"), "module x\n\ngo 1.23\n")

	result, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range result.Findings {
		if f.Code == "CO005" && filepath.ToSlash(f.Path) == "payments-svc" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected CO005 for payments-svc, got %+v", result.Findings)
	}
}

func TestScanRepo_CO005_SuppressedByParentCatalog(t *testing.T) {
	dir := t.TempDir()
	svc := filepath.Join(dir, "payments-svc")
	writeFile(t, filepath.Join(svc, "Dockerfile"), "FROM alpine\n")
	writeFile(t, filepath.Join(svc, "go.mod"), "module x\n\ngo 1.23\n")
	writeFile(t, filepath.Join(dir, "catalog-info.yaml"), `
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: root
spec:
  owner: group:default/a
  type: service
  lifecycle: production
`)

	result, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if hasCode(result.Findings, "CO005") {
		t.Errorf("expected no CO005 when a parent-directory catalog-info.yaml exists, got %+v", result.Findings)
	}
}

func TestScanRepo_CO005_NotFlaggedWithoutBothFiles(t *testing.T) {
	dir := t.TempDir()
	svc := filepath.Join(dir, "just-a-dockerfile-dir")
	writeFile(t, filepath.Join(svc, "Dockerfile"), "FROM alpine\n")

	result, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if hasCode(result.Findings, "CO005") {
		t.Errorf("expected no CO005 without a package manifest, got %+v", result.Findings)
	}
}

func TestScanRepo_IgnoreFile(t *testing.T) {
	dir := t.TempDir()
	svc := filepath.Join(dir, "vendored-fixture")
	writeFile(t, filepath.Join(svc, "Dockerfile"), "FROM alpine\n")
	writeFile(t, filepath.Join(svc, "package.json"), "{}\n")
	writeFile(t, filepath.Join(dir, ".catalogownergapignore"), "vendored-fixture\n")

	result, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if hasCode(result.Findings, "CO005") {
		t.Errorf("expected ignored dir to be skipped, got %+v", result.Findings)
	}
}

func TestScanRepo_WellFormedNoFindings(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "catalog-info.yaml"), `
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: billing-service
spec:
  type: service
  lifecycle: production
  owner: group:default/billing-team
`)
	result, err := ScanRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Findings) != 0 {
		t.Errorf("expected no findings, got %+v", result.Findings)
	}
}
