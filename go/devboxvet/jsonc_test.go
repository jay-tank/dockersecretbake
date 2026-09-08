package main

import "testing"

func TestParseDevContainer_StripsCommentsAndTrailingCommas(t *testing.T) {
	src := []byte(`{
  // a line comment
  "name": "demo",
  /* a block
     comment */
  "privileged": true,
  "runArgs": [
    "--cap-add=ALL", // trailing comma above and a comment here
  ],
}`)
	dc, err := ParseDevContainer(src)
	if err != nil {
		t.Fatalf("ParseDevContainer: %v", err)
	}
	if dc.Privileged == nil || !*dc.Privileged {
		t.Fatalf("expected privileged=true, got %+v", dc.Privileged)
	}
	if len(dc.RunArgs) != 1 || dc.RunArgs[0] != "--cap-add=ALL" {
		t.Fatalf("unexpected runArgs: %+v", dc.RunArgs)
	}
}

func TestParseDevContainer_StringContainingSlashesUnaffected(t *testing.T) {
	src := []byte(`{
  "mounts": ["source=/var/run/docker.sock,target=/var/run/docker.sock,type=bind"]
}`)
	dc, err := ParseDevContainer(src)
	if err != nil {
		t.Fatalf("ParseDevContainer: %v", err)
	}
	if len(dc.Mounts) != 1 {
		t.Fatalf("expected 1 mount, got %d", len(dc.Mounts))
	}
	if !mountIsDockerSocket(dc.Mounts[0]) {
		t.Fatalf("expected mount to be recognized as docker.sock")
	}
}

func TestParseDevContainer_EscapedQuoteInString(t *testing.T) {
	src := []byte(`{"name": "a \"quoted\" name", "remoteUser": "vscode"}`)
	dc, err := ParseDevContainer(src)
	if err != nil {
		t.Fatalf("ParseDevContainer: %v", err)
	}
	if dc.RemoteUser != "vscode" {
		t.Fatalf("expected remoteUser vscode, got %q", dc.RemoteUser)
	}
}
