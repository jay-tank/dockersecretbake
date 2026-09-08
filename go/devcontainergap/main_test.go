package main

import (
	"bytes"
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

func TestRun_BadExampleExitsOne(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".devcontainer", "devcontainer.json"), `{
  "privileged": true,
  "mounts": ["source=/var/run/docker.sock,target=/var/run/docker.sock,type=bind"]
}`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", dir}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; stderr=%s", code, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("DC001")) {
		t.Fatalf("expected DC001 in output: %s", stdout.String())
	}
}

func TestRun_CleanExampleExitsZero(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".devcontainer", "devcontainer.json"), `{
  "remoteUser": "vscode"
}`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestRun_StrictEscalatesWarningOnly(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".devcontainer", "devcontainer.json"), `{
  "remoteUser": "vscode",
  "runArgs": ["--cap-add=SYS_PTRACE"]
}`)
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 without --strict, got %d", code)
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"check", dir, "--strict"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1 with --strict, got %d", code)
	}
}

func TestRun_RepoIgnoreFileSuppressesCode(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".devcontainer", "devcontainer.json"), `{
  "remoteUser": "vscode",
  "runArgs": ["--cap-add=SYS_PTRACE"]
}`)
	writeFile(t, filepath.Join(dir, ".devcontainer", ".devcontainergapignore"), "DC003\n")

	var stdout, stderr bytes.Buffer
	code := run([]string{"check", dir, "--strict"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0 with DC003 ignored, got %d; stdout=%s", code, stdout.String())
	}
}

func TestRun_JSONOutputIsValidArray(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".devcontainer", "devcontainer.json"), `{"privileged": true}`)

	var stdout, stderr bytes.Buffer
	code := run([]string{"check", dir, "--json"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if stdout.Len() == 0 || stdout.Bytes()[0] != '[' {
		t.Fatalf("expected JSON array output, got %s", stdout.String())
	}
}

func TestRun_NoDevContainerFoundExitsTwo(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", dir}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_UsageErrorExitsTwo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}

func TestRun_DockerfileDockerSocketAndComposeFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".devcontainer", "devcontainer.json"), `{
  "dockerComposeFile": "docker-compose.yml",
  "service": "app"
}`)
	writeFile(t, filepath.Join(dir, ".devcontainer", "docker-compose.yml"), "services:\n  app:\n    privileged: true\n")

	var stdout, stderr bytes.Buffer
	code := run([]string{"check", dir}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("docker-compose.yml")) {
		t.Fatalf("expected compose file finding: %s", stdout.String())
	}
}
