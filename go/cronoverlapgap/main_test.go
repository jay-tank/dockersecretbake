package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRun_UsageError(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{}, &out, &errBuf)
	if code != 2 {
		t.Errorf("got exit %d, want 2", code)
	}
	code = run([]string{"notcheck"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("got exit %d, want 2", code)
	}
}

func TestRun_MissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/does-not-exist.yaml"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("got exit %d, want 2", code)
	}
}

func TestRun_UnknownFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/clean.yaml", "--bogus"}, &out, &errBuf)
	if code != 2 {
		t.Errorf("got exit %d, want 2", code)
	}
}

func TestRun_Dangerous_ExitsBlocker(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/dangerous.yaml"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("got exit %d, want 1; stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "CO001") {
		t.Errorf("expected CO001 in output, got %q", out.String())
	}
}

func TestRun_LongIntervalNoPolicy_ExitsZeroByDefault(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/long-interval-no-policy.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("got exit %d, want 0; stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "CO002") {
		t.Errorf("expected CO002 in output, got %q", out.String())
	}
}

func TestRun_LongIntervalNoPolicy_StrictExitsOne(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/long-interval-no-policy.yaml", "--strict"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("got exit %d, want 1 under --strict; stderr=%s", code, errBuf.String())
	}
}

func TestRun_ExplicitForbid_ExitsZero(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/explicit-forbid.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("got exit %d, want 0; stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "No CronJob concurrency-overlap risks found") {
		t.Errorf("expected clean message, got %q", out.String())
	}
}

func TestRun_Clean_MultipleCronJobs(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/clean.yaml"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("got exit %d, want 0; stderr=%s", code, errBuf.String())
	}
}

func TestRun_JSONOutput(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "testdata/dangerous.yaml", "--json"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("got exit %d, want 1", code)
	}
	var findings []Finding
	if err := json.Unmarshal(out.Bytes(), &findings); err != nil {
		t.Fatalf("output isn't valid JSON: %v (%q)", err, out.String())
	}
	if len(findings) != 1 || findings[0].Code != "CO001" {
		t.Errorf("got %+v", findings)
	}
}
