package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestLoadChurnFromGit exercises the real git shell-out against a small,
// throwaway repo created for the test. This keeps the core scoring logic
// (rank_test.go) fast and deterministic via injected map[string]int data,
// while still giving LoadChurnFromGit itself real coverage.
func TestLoadChurnFromGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	run("init", "-q")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "test")

	filePath := filepath.Join(dir, "foo.go")
	if err := os.WriteFile(filePath, []byte("package foo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "foo.go")
	run("commit", "-q", "-m", "commit 1")

	if err := os.WriteFile(filePath, []byte("package foo\n\nfunc Foo() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "foo.go")
	run("commit", "-q", "-m", "commit 2")

	churn, err := LoadChurnFromGit(dir, []string{"foo.go"})
	if err != nil {
		t.Fatalf("LoadChurnFromGit: %v", err)
	}
	if churn["foo.go"] != 2 {
		t.Fatalf("expected churn 2, got %d", churn["foo.go"])
	}
}

func TestLoadChurnFromGit_UnknownFile(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	churn, err := LoadChurnFromGit(dir, []string{"never-existed.go"})
	if err != nil {
		t.Fatalf("LoadChurnFromGit: %v", err)
	}
	if churn["never-existed.go"] != 0 {
		t.Fatalf("expected churn 0, got %d", churn["never-existed.go"])
	}
}
