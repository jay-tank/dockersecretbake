package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanFile_BashMixedFixture(t *testing.T) {
	findings, err := ScanFile("testdata/bash_mixed.bash_history", "")
	if err != nil {
		t.Fatal(err)
	}
	var sh001, sh002 int
	for _, f := range findings {
		switch f.Rule {
		case SH001:
			sh001++
		case SH002:
			sh002++
		}
	}
	if sh001 == 0 {
		t.Errorf("expected at least one SH001 finding in bash fixture, got findings=%+v", findings)
	}
	if sh002 == 0 {
		t.Errorf("expected at least one SH002 finding in bash fixture, got findings=%+v", findings)
	}
}

func TestScanFile_CleanFixtureHasNoFindings(t *testing.T) {
	findings, err := ScanFile("testdata/clean.bash_history", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings in clean fixture, got %+v", findings)
	}
}

func TestScanFile_ZshExtendedFixture(t *testing.T) {
	findings, err := ScanFile("testdata/zsh_extended_mixed.zsh_history", "")
	if err != nil {
		t.Fatal(err)
	}
	var sh001, sh002 int
	for _, f := range findings {
		if f.Format != string(FormatZsh) {
			t.Errorf("expected zsh format on finding, got %q", f.Format)
		}
		switch f.Rule {
		case SH001:
			sh001++
		case SH002:
			sh002++
		}
	}
	if sh001 == 0 || sh002 == 0 {
		t.Fatalf("expected both SH001 and SH002 findings in zsh fixture, got %+v", findings)
	}
}

func TestScanFile_FishFixture(t *testing.T) {
	findings, err := ScanFile("testdata/fish_history", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) == 0 {
		t.Fatal("expected findings in fish fixture")
	}
	for _, f := range findings {
		if f.Format != string(FormatFish) {
			t.Errorf("expected fish format, got %q", f.Format)
		}
	}
}

func TestScanFile_NoFindingsContainFullSecret(t *testing.T) {
	// Read every fixture's raw secret-bearing lines and confirm none of the
	// rendered finding messages contain the literal fake-secret substrings
	// used in the fixtures, i.e. redaction is actually applied end to end.
	rawSecrets := []string{
		"sk-thisisatestkeynotreal1234567890",
		"notarealsecretvalue1234567890AB",
		"notarealpassword987",
		"notarealtoken1234567890AB",
	}

	for _, fixture := range []string{
		"testdata/bash_mixed.bash_history",
		"testdata/zsh_extended_mixed.zsh_history",
		"testdata/fish_history",
	} {
		findings, err := ScanFile(fixture, "")
		if err != nil {
			t.Fatal(err)
		}
		out, err := RenderJSON(findings)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range rawSecrets {
			if containsSubstring(out, secret) {
				t.Errorf("fixture %s: rendered JSON output leaked full secret %q:\n%s", fixture, secret, out)
			}
		}
		text := RenderText(findings)
		for _, secret := range rawSecrets {
			if containsSubstring(text, secret) {
				t.Errorf("fixture %s: rendered text output leaked full secret %q:\n%s", fixture, secret, text)
			}
		}
	}
}

func TestScanFile_MissingFileErrors(t *testing.T) {
	_, err := ScanFile(filepath.Join(t.TempDir(), "does-not-exist"), "")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestScanFile_ForceFormatOverridesDetection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weird-name.log")
	content := ": 1700000000:0;export API_TOKEN=notarealtoken12345\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := ScanFile(path, FormatZsh)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding with forced zsh format, got %+v", findings)
	}
}
