package main

import (
	"strings"
	"testing"
)

func TestCheckDevContainer_Privileged(t *testing.T) {
	raw := []byte(`{
  "privileged": true
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 1 || findings[0].Code != "DC001" || findings[0].Severity != Blocker {
		t.Fatalf("unexpected findings: %+v", findings)
	}
	if findings[0].Line != 2 {
		t.Fatalf("expected line 2, got %d", findings[0].Line)
	}
}

func TestCheckDevContainer_DockerSockMounts(t *testing.T) {
	raw := []byte(`{
  "mounts": ["source=/var/run/docker.sock,target=/var/run/docker.sock,type=bind"]
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 1 || findings[0].Code != "DC002" {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestCheckDevContainer_DockerSockLegacyRunArgs(t *testing.T) {
	raw := []byte(`{
  "runArgs": ["-v", "/var/run/docker.sock:/var/run/docker.sock"]
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 1 || findings[0].Code != "DC002" {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestCheckDevContainer_DangerousCapAll(t *testing.T) {
	raw := []byte(`{
  "runArgs": ["--cap-add=ALL"]
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 1 || findings[0].Code != "DC003" || findings[0].Severity != Warning {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestCheckDevContainer_SafeCapNotFlagged(t *testing.T) {
	raw := []byte(`{
  "runArgs": ["--cap-add=NET_ADMIN"]
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckDevContainer_NoRemoteUserNoDockerfileUser(t *testing.T) {
	raw := []byte(`{"name": "x"}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	opts := CheckOptions{
		DevContainerPath: "devcontainer.json",
		RawJSON:          raw,
		DockerfileData:   []byte("FROM debian:bookworm-slim\nRUN apt-get update\n"),
	}
	findings := CheckDevContainer(dc, opts)
	if len(findings) != 1 || findings[0].Code != "DC004" {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestCheckDevContainer_RemoteUserSetSuppressesDC004(t *testing.T) {
	raw := []byte(`{"remoteUser": "vscode"}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	opts := CheckOptions{
		DevContainerPath: "devcontainer.json",
		RawJSON:          raw,
		DockerfileData:   []byte("FROM debian:bookworm-slim\n"),
	}
	findings := CheckDevContainer(dc, opts)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckDevContainer_DockerfileWithUserSuppressesDC004(t *testing.T) {
	raw := []byte(`{}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	opts := CheckOptions{
		DevContainerPath: "devcontainer.json",
		RawJSON:          raw,
		DockerfileData:   []byte("FROM debian:bookworm-slim\nUSER vscode\n"),
	}
	findings := CheckDevContainer(dc, opts)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckDevContainer_NoDockerfileResolvedSkipsDC004(t *testing.T) {
	raw := []byte(`{}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	// DockerfileData is nil (unresolved) — DC004 must not fire since
	// devcontainergap has no information to conclude root-by-default.
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckDevContainer_InlineIgnoreSameLine(t *testing.T) {
	raw := []byte(`{
  "privileged": true // devcontainergap:ignore DC001
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 0 {
		t.Fatalf("expected inline ignore to suppress DC001, got %+v", findings)
	}
}

func TestCheckDevContainer_InlineIgnorePrecedingLine(t *testing.T) {
	raw := []byte(`{
  // devcontainergap:ignore DC001
  "privileged": true
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 0 {
		t.Fatalf("expected inline ignore to suppress DC001, got %+v", findings)
	}
}

func TestCheckDevContainer_InlineIgnoreWrongCodeDoesNotSuppress(t *testing.T) {
	raw := []byte(`{
  "privileged": true // devcontainergap:ignore DC002
}`)
	dc, err := ParseDevContainer(raw)
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckDevContainer(dc, CheckOptions{DevContainerPath: "devcontainer.json", RawJSON: raw})
	if len(findings) != 1 || findings[0].Code != "DC001" {
		t.Fatalf("expected DC001 to still fire, got %+v", findings)
	}
}

func TestComposeHasPrivileged(t *testing.T) {
	data := []byte("services:\n  app:\n    image: debian\n    privileged: true\n")
	line := composeHasPrivileged(data)
	if line != 4 {
		t.Fatalf("expected line 4, got %d", line)
	}
}

func TestComposeHasPrivileged_NoMatch(t *testing.T) {
	data := []byte("services:\n  app:\n    image: debian\n")
	if line := composeHasPrivileged(data); line != 0 {
		t.Fatalf("expected 0, got %d", line)
	}
}

func TestDockerfileHasUserInstruction(t *testing.T) {
	cases := []struct {
		name string
		data string
		want bool
	}{
		{"has user", "FROM debian\nUSER app\n", true},
		{"lowercase user", "FROM debian\nuser app\n", true},
		{"no user", "FROM debian\nRUN echo hi\n", false},
		{"user in comment only", "FROM debian\n# USER app\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := dockerfileHasUserInstruction([]byte(c.data))
			if got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestRunArgsDangerousCaps(t *testing.T) {
	if caps := runArgsDangerousCaps([]string{"--cap-add=ALL"}); len(caps) != 1 {
		t.Fatalf("expected 1 cap, got %+v", caps)
	}
	if caps := runArgsDangerousCaps([]string{"--cap-add", "SYS_ADMIN"}); len(caps) != 1 {
		t.Fatalf("expected 1 cap, got %+v", caps)
	}
	if caps := runArgsDangerousCaps([]string{"--cap-add=NET_ADMIN"}); len(caps) != 0 {
		t.Fatalf("expected 0 caps, got %+v", caps)
	}
}

func TestRunArgsDockerSocket(t *testing.T) {
	if !runArgsDockerSocket([]string{"-v", "/var/run/docker.sock:/var/run/docker.sock"}) {
		t.Fatal("expected true")
	}
	if !runArgsDockerSocket([]string{"--mount=type=bind,source=/var/run/docker.sock,target=/var/run/docker.sock"}) {
		t.Fatal("expected true")
	}
	if runArgsDockerSocket([]string{"-v", "/home/me:/workspace"}) {
		t.Fatal("expected false")
	}
}

func TestRenderText_NoFindings(t *testing.T) {
	out := RenderText(nil)
	if !strings.Contains(out, "No insecure") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRenderJSON_EmptyIsArray(t *testing.T) {
	out, err := RenderJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Fatalf("expected [], got %q", out)
	}
}
