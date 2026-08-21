package main

import "testing"

func TestCheckManifests_Clean(t *testing.T) {
	manifests := []Manifest{{Ecosystem: "npm", Path: "package.json", Version: "1.2.3"}}
	entries := []ChangelogEntry{{Version: "1.2.3"}}
	findings := CheckManifests(manifests, entries, true)
	if len(findings) != 0 {
		t.Fatalf("got %+v, want no findings", findings)
	}
}

func TestCheckManifests_CD001MissingHeading(t *testing.T) {
	manifests := []Manifest{{Ecosystem: "npm", Path: "package.json", Version: "1.2.3"}}
	entries := []ChangelogEntry{{Version: "1.2.0"}}
	findings := CheckManifests(manifests, entries, true)
	if len(findings) != 1 || findings[0].Code != CD001 {
		t.Fatalf("got %+v, want single CD001 finding", findings)
	}
	if findings[0].Severity != Blocker {
		t.Errorf("got severity %q, want blocker", findings[0].Severity)
	}
}

func TestCheckManifests_CD002WeakSignalWhenNoUnreleasedAndTopMismatched(t *testing.T) {
	manifests := []Manifest{{Ecosystem: "npm", Path: "package.json", Version: "1.2.3"}}
	entries := []ChangelogEntry{{Version: "1.2.0"}}
	findings := CheckManifests(manifests, entries, false)

	var codes []string
	for _, f := range findings {
		codes = append(codes, f.Code)
	}
	if len(findings) != 2 {
		t.Fatalf("got codes %v, want both CD001 and CD002", codes)
	}
	foundCD002 := false
	for _, f := range findings {
		if f.Code == CD002 {
			foundCD002 = true
			if f.Severity != Warning {
				t.Errorf("CD002 severity = %q, want warning", f.Severity)
			}
		}
	}
	if !foundCD002 {
		t.Errorf("expected CD002 among findings, got %v", codes)
	}
}

func TestCheckManifests_NoUnreleasedButTopMatches_NoCD002(t *testing.T) {
	// CD001 doesn't fire (version matches somewhere), and the top entry
	// actually matches the manifest, so CD002's weaker heuristic shouldn't
	// fire either.
	manifests := []Manifest{{Ecosystem: "npm", Path: "package.json", Version: "1.2.3"}}
	entries := []ChangelogEntry{{Version: "1.2.3"}, {Version: "1.2.0"}}
	findings := CheckManifests(manifests, entries, false)
	if len(findings) != 0 {
		t.Fatalf("got %+v, want no findings", findings)
	}
}

func TestCheckManifests_UnreleasedSectionSuppressesCD002(t *testing.T) {
	manifests := []Manifest{{Ecosystem: "npm", Path: "package.json", Version: "1.2.3"}}
	entries := []ChangelogEntry{{Version: "1.2.0"}}
	findings := CheckManifests(manifests, entries, true)
	if len(findings) != 1 || findings[0].Code != CD001 {
		t.Fatalf("got %+v, want only CD001 (Unreleased section present suppresses CD002)", findings)
	}
}

func TestCheckManifests_MultipleManifests(t *testing.T) {
	manifests := []Manifest{
		{Ecosystem: "npm", Path: "package.json", Version: "1.2.3"},
		{Ecosystem: "python", Path: "pyproject.toml", Version: "9.9.9"},
	}
	entries := []ChangelogEntry{{Version: "1.2.3"}}
	findings := CheckManifests(manifests, entries, true)
	if len(findings) != 1 || findings[0].Manifest != "pyproject.toml" {
		t.Fatalf("got %+v, want single CD001 for pyproject.toml", findings)
	}
}
