package main

// Integration tests that build a REAL throwaway git repository (via actual
// `git` subprocess calls against a t.TempDir()) and drive checkpointleak's
// tracked/untracked, LFS-coverage, and gitignore-matching logic against it
// end to end. Faking `git ls-files` output would defeat the entire point of
// this tool, since its whole value proposition is "ask git the truth, don't
// guess" — so these tests genuinely exercise `git init`, `git add`,
// `git commit`.
//
// All "checkpoint" fixtures used below are tiny (a handful of bytes),
// obviously-fake placeholder content — the tool only cares about a file's
// extension, its git-tracked state, and .gitattributes/.gitignore coverage,
// never its actual bytes, so there is no need for real multi-MB model
// weights in the test suite.

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available on PATH")
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newRealGitRepo(t *testing.T) string {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	// Silence any global gitignore / template influence from the host.
	runGit(t, dir, "config", "core.excludesFile", "")
	return dir
}

func TestIntegration_TrackedCheckpointNotLFSCovered_CL001(t *testing.T) {
	repo := newRealGitRepo(t)

	writeFile(t, filepath.Join(repo, "model.pt"), "fake weights, not a real checkpoint")
	runGit(t, repo, "add", "model.pt")
	runGit(t, repo, "commit", "-q", "-m", "accidentally commit model weights")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Rule != CL001 {
		t.Fatalf("expected exactly one CL001 finding, got %+v", findings)
	}
	if findings[0].Severity != Blocker {
		t.Errorf("expected CL001 to be a blocker, got %s", findings[0].Severity)
	}
}

func TestIntegration_TrackedCheckpointCoveredByLFS_Clean(t *testing.T) {
	repo := newRealGitRepo(t)

	writeFile(t, filepath.Join(repo, ".gitattributes"), "*.pt filter=lfs diff=lfs merge=lfs -text\n")
	writeFile(t, filepath.Join(repo, "model.pt"), "fake weights")
	runGit(t, repo, "add", ".gitattributes", "model.pt")
	runGit(t, repo, "commit", "-q", "-m", "add model with lfs coverage")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings when the file is LFS-covered, got %+v", findings)
	}
}

func TestIntegration_UntrackedCheckpointNotGitignoredNotLFS_CL002(t *testing.T) {
	repo := newRealGitRepo(t)

	// No .gitattributes, no .gitignore: the file sits on disk, untracked,
	// and nothing would stop `git add .` from picking it up.
	writeFile(t, filepath.Join(repo, "model.ckpt"), "fake checkpoint bytes")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Rule != CL002 {
		t.Fatalf("expected exactly one CL002 finding, got %+v", findings)
	}
	if findings[0].Severity != Warning {
		t.Errorf("expected CL002 to be a warning, got %s", findings[0].Severity)
	}
}

func TestIntegration_UntrackedCheckpointProtectedByGitignore_Clean(t *testing.T) {
	repo := newRealGitRepo(t)

	writeFile(t, filepath.Join(repo, ".gitignore"), "*.ckpt\n")
	writeFile(t, filepath.Join(repo, "model.ckpt"), "fake checkpoint bytes")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings when .gitignore actually protects the file, got %+v", findings)
	}
}

func TestIntegration_UntrackedCheckpointCoveredByLFSButNotGitignored_Clean(t *testing.T) {
	repo := newRealGitRepo(t)

	// Not yet `git add`ed, but a .gitattributes LFS rule is already staged
	// to catch it the moment it is added — this is the correct setup, no
	// finding should be raised even though the file isn't gitignored.
	writeFile(t, filepath.Join(repo, ".gitattributes"), "*.pt filter=lfs diff=lfs merge=lfs -text\n")
	writeFile(t, filepath.Join(repo, "model.pt"), "fake weights")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings when the file is already LFS-covered, got %+v", findings)
	}
}

func TestIntegration_PickleWithoutModelContextNeverFlagged(t *testing.T) {
	repo := newRealGitRepo(t)

	writeFile(t, filepath.Join(repo, "notebooks", "analysis.pkl"), "not a real model")
	runGit(t, repo, "add", "notebooks/analysis.pkl")
	runGit(t, repo, "commit", "-q", "-m", "add analysis pickle")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("a lone .pkl with no ML-shaped context must never be flagged, got %+v", findings)
	}
}

func TestIntegration_HuggingFaceStyleBinFlagged(t *testing.T) {
	repo := newRealGitRepo(t)

	writeFile(t, filepath.Join(repo, "models", "bert-base", "config.json"), "{}")
	writeFile(t, filepath.Join(repo, "models", "bert-base", "pytorch_model.bin"), "fake weights")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-q", "-m", "add hf-style model dir")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Rule != CL001 {
		t.Fatalf("expected exactly one CL001 finding for the HF-style .bin, got %+v", findings)
	}
	if findings[0].Path != "models/bert-base/pytorch_model.bin" {
		t.Errorf("expected finding for models/bert-base/pytorch_model.bin, got %s", findings[0].Path)
	}
}

func TestIntegration_NestedGitattributesOverridesRoot(t *testing.T) {
	repo := newRealGitRepo(t)

	// Root .gitattributes does not cover .ckpt, but a nested one scoped to
	// services/api does.
	writeFile(t, filepath.Join(repo, ".gitattributes"), "*.pt filter=lfs diff=lfs merge=lfs -text\n")
	writeFile(t, filepath.Join(repo, "services", "api", ".gitattributes"), "*.ckpt filter=lfs diff=lfs merge=lfs -text\n")
	writeFile(t, filepath.Join(repo, "services", "api", "model.ckpt"), "fake weights")
	// A sibling package with the same extension but no nested LFS coverage.
	writeFile(t, filepath.Join(repo, "services", "worker", "model.ckpt"), "fake weights")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-q", "-m", "add services")

	findings, err := Check(repo, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 {
		t.Fatalf("expected exactly one CL001 finding (the uncovered worker file), got %+v", findings)
	}
	if findings[0].Path != "services/worker/model.ckpt" {
		t.Errorf("expected finding for services/worker/model.ckpt, got %s", findings[0].Path)
	}
}

func TestIntegration_StrictFailsOnCL002(t *testing.T) {
	repo := newRealGitRepo(t)
	writeFile(t, filepath.Join(repo, "model.onnx"), "fake weights")

	var stdout, stderr fakeWriter
	code := run([]string{"scan", repo}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0 without --strict (CL002 is a warning), got %d", code)
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"scan", repo, "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1 under --strict with a CL002 finding, got %d", code)
	}
}

func TestIntegration_CLIEndToEnd(t *testing.T) {
	repo := newRealGitRepo(t)
	writeFile(t, filepath.Join(repo, "model.safetensors"), "fake weights")
	runGit(t, repo, "add", "model.safetensors")
	runGit(t, repo, "commit", "-q", "-m", "leak")

	var stdout, stderr fakeWriter
	code := run([]string{"scan", repo, "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d; stderr=%s", code, stderr.String())
	}
	if !containsSubstring(stdout.String(), "CL001") {
		t.Errorf("expected CL001 in JSON output, got %s", stdout.String())
	}
}

func TestIntegration_CLINotAGitRepo(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr fakeWriter
	code := run([]string{"scan", dir}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit code 2 for non-git directory, got %d", code)
	}
}
