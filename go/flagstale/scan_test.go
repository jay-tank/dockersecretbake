package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func TestScanFileGoIfElse(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

func handler() {
	if flags.IsEnabled("new-checkout") {
		newFlow()
	} else {
		oldFlow()
	}
}
`)

	checks, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(checks) != 1 {
		t.Fatalf("got %d checks, want 1", len(checks))
	}
	c := checks[0]
	if c.FlagKey != "new-checkout" {
		t.Errorf("flag key: got %q, want new-checkout", c.FlagKey)
	}
	if c.Language != LangGo {
		t.Errorf("language: got %q, want go", c.Language)
	}
	if !c.IsIfCond {
		t.Error("expected IsIfCond true")
	}
	if !c.HasElse {
		t.Error("expected HasElse true")
	}
}

func TestScanFileGoIfNoElse(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

func handler() {
	if legacyFlags.IsEnabled("legacy-cart") {
		doOldThing()
	}
	doOtherThing()
}
`)

	checks, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(checks) != 1 {
		t.Fatalf("got %d checks, want 1", len(checks))
	}
	if !checks[0].IsIfCond {
		t.Error("expected IsIfCond true")
	}
	if checks[0].HasElse {
		t.Error("expected HasElse false")
	}
}

func TestScanFileJavaScript(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.ts", `function render() {
  if (featureFlag('dark-mode')) {
    renderDark();
  } else {
    renderLight();
  }
}

if (ldClient.variation('new-checkout', false)) {
  go();
}

if (flags.isEnabled('killed-flag')) {
  doThing();
}
`)

	checks, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(checks) != 3 {
		t.Fatalf("got %d checks, want 3", len(checks))
	}
	if checks[0].FlagKey != "dark-mode" || !checks[0].HasElse {
		t.Errorf("checks[0]: got %+v", checks[0])
	}
	if checks[1].FlagKey != "new-checkout" || checks[1].HasElse {
		t.Errorf("checks[1]: got %+v", checks[1])
	}
	if checks[2].FlagKey != "killed-flag" {
		t.Errorf("checks[2]: got %+v", checks[2])
	}
}

func TestScanFilePython(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.py", `def handler():
    if is_enabled("new-checkout"):
        new_flow()
    else:
        old_flow()

    if ld_client.variation("legacy-cart", False):
        old_thing()

    other_thing()
`)

	checks, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(checks) != 2 {
		t.Fatalf("got %d checks, want 2", len(checks))
	}
	if checks[0].FlagKey != "new-checkout" || !checks[0].HasElse {
		t.Errorf("checks[0]: got %+v", checks[0])
	}
	if checks[1].FlagKey != "legacy-cart" || checks[1].HasElse {
		t.Errorf("checks[1]: got %+v", checks[1])
	}
}

func TestScanFileNonIfUsage(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.go", `package main

func handler() {
	enabled := flags.IsEnabled("new-checkout")
	use(enabled)
}
`)

	checks, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(checks) != 1 {
		t.Fatalf("got %d checks, want 1", len(checks))
	}
	if checks[0].IsIfCond {
		t.Error("expected IsIfCond false for a call assigned to a variable")
	}
}

func TestScanDirIgnoresVendorAndNodeModules(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "vendor"), 0o755)
	os.MkdirAll(filepath.Join(dir, "node_modules"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	writeFile(t, filepath.Join(dir, "vendor"), "v.go", `if flags.IsEnabled("x") {}`)
	writeFile(t, filepath.Join(dir, "node_modules"), "n.js", `if (featureFlag('x')) {}`)
	writeFile(t, filepath.Join(dir, ".git"), "g.go", `if flags.IsEnabled("x") {}`)
	writeFile(t, dir, "real.go", `package main
func f() {
	if flags.IsEnabled("real-flag") {
	}
}
`)

	checks, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(checks) != 1 {
		t.Fatalf("got %d checks, want 1 (vendor/node_modules/.git should be skipped): %+v", len(checks), checks)
	}
	if checks[0].FlagKey != "real-flag" {
		t.Errorf("got flag key %q, want real-flag", checks[0].FlagKey)
	}
}

func TestScanFileIgnoresUnknownExtension(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "notes.txt", `if flags.IsEnabled("x") {}`)

	checks, err := ScanDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(checks) != 0 {
		t.Fatalf("got %d checks, want 0", len(checks))
	}
}
