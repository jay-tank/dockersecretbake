package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePackageJSON(t *testing.T) {
	v, err := parsePackageJSON([]byte(`{"name": "foo", "version": "1.2.3"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "1.2.3" {
		t.Errorf("got %q, want 1.2.3", v)
	}
}

func TestParsePackageJSON_Invalid(t *testing.T) {
	_, err := parsePackageJSON([]byte(`not json`))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestParsePyprojectTOML_PEP621(t *testing.T) {
	data := []byte(`
[build-system]
requires = ["setuptools"]

[project]
name = "foo"
version = "2.3.4"
`)
	v, err := parsePyprojectTOML(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "2.3.4" {
		t.Errorf("got %q, want 2.3.4", v)
	}
}

func TestParsePyprojectTOML_Poetry(t *testing.T) {
	data := []byte(`
[tool.poetry]
name = "foo"
version = "0.9.0"
description = "x"
`)
	v, err := parsePyprojectTOML(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "0.9.0" {
		t.Errorf("got %q, want 0.9.0", v)
	}
}

func TestParsePyprojectTOML_PrefersProjectOverPoetry(t *testing.T) {
	data := []byte(`
[project]
version = "1.0.0"

[tool.poetry]
version = "0.1.0"
`)
	v, err := parsePyprojectTOML(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "1.0.0" {
		t.Errorf("got %q, want 1.0.0", v)
	}
}

func TestParseCargoTOML(t *testing.T) {
	data := []byte(`
[package]
name = "foo"
version = "3.1.0"
edition = "2021"

[dependencies]
serde = "1.0"
`)
	v, err := parseCargoTOML(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "3.1.0" {
		t.Errorf("got %q, want 3.1.0", v)
	}
}

func TestParseCargoTOML_VersionInWrongSectionIgnored(t *testing.T) {
	data := []byte(`
[package]
name = "foo"

[dependencies]
version = "9.9.9"
`)
	v, err := parseCargoTOML(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "" {
		t.Errorf("got %q, want empty (version belongs to [dependencies], not [package])", v)
	}
}

func TestFindManifests(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"version":"1.0.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte("[package]\nversion = \"2.0.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	manifests, err := FindManifests(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(manifests) != 2 {
		t.Fatalf("got %d manifests, want 2", len(manifests))
	}
}

func TestFindManifests_NoneFound(t *testing.T) {
	dir := t.TempDir()
	manifests, err := FindManifests(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(manifests) != 0 {
		t.Fatalf("got %d manifests, want 0", len(manifests))
	}
}

func TestFindManifests_UnparsableJSONErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := FindManifests(dir)
	if err == nil {
		t.Fatal("expected error for unparsable package.json")
	}
}
