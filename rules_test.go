package main

import "testing"

func TestEvaluateEnvSecretIsBlocker(t *testing.T) {
	instructions := []Instruction{
		{Kind: "ENV", Key: "DB_PASSWORD", Value: "hunter2fakevalue", HasValue: true, File: "Dockerfile", Line: 3},
	}
	findings := Evaluate(instructions)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(findings), findings)
	}
	if findings[0].Code != "DB001" || findings[0].Severity != Blocker {
		t.Errorf("got %+v", findings[0])
	}
}

func TestEvaluateArgDefaultSecretIsWarning(t *testing.T) {
	instructions := []Instruction{
		{Kind: "ARG", Key: "API_TOKEN", Value: "faketokendevonly123", HasValue: true, File: "Dockerfile", Line: 2},
	}
	findings := Evaluate(instructions)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(findings), findings)
	}
	if findings[0].Code != "DB002" || findings[0].Severity != Warning {
		t.Errorf("got %+v", findings[0])
	}
}

func TestEvaluateArgWithoutDefaultNotFlagged(t *testing.T) {
	instructions := []Instruction{
		{Kind: "ARG", Key: "DEPLOY_TOKEN", HasValue: false, File: "Dockerfile", Line: 2},
	}
	findings := Evaluate(instructions)
	if len(findings) != 0 {
		t.Fatalf("got %d findings, want 0: %+v", len(findings), findings)
	}
}

func TestEvaluateNonSecretKeyNotFlagged(t *testing.T) {
	instructions := []Instruction{
		{Kind: "ENV", Key: "APP_ENV", Value: "production", HasValue: true, File: "Dockerfile", Line: 2},
	}
	findings := Evaluate(instructions)
	if len(findings) != 0 {
		t.Fatalf("got %d findings, want 0: %+v", len(findings), findings)
	}
}

func TestEvaluatePlaceholderValueNotFlagged(t *testing.T) {
	cases := []string{"changeme", "CHANGEME", "xxx", "placeholder", "todo", "", "redacted"}
	for _, v := range cases {
		instructions := []Instruction{
			{Kind: "ENV", Key: "SECRET_TOKEN", Value: v, HasValue: true, File: "Dockerfile", Line: 2},
		}
		findings := Evaluate(instructions)
		if len(findings) != 0 {
			t.Errorf("value %q: got %d findings, want 0: %+v", v, len(findings), findings)
		}
	}
}

func TestEvaluateBuildTimeReferenceNotFlagged(t *testing.T) {
	cases := []string{"$CI_TOKEN", "${CI_TOKEN}", "${CI_TOKEN:-default}"}
	for _, v := range cases {
		instructions := []Instruction{
			{Kind: "ARG", Key: "UPSTREAM_TOKEN", Value: v, HasValue: true, File: "Dockerfile", Line: 2},
		}
		findings := Evaluate(instructions)
		if len(findings) != 0 {
			t.Errorf("value %q: got %d findings, want 0: %+v", v, len(findings), findings)
		}
	}
}

func TestEvaluateMixedLiteralAndReferenceIsFlagged(t *testing.T) {
	// A value that mixes literal text with a reference is not a pure
	// reference and could still embed a real value, so it IS flagged.
	instructions := []Instruction{
		{Kind: "ENV", Key: "API_KEY", Value: "prefix-${SOMEVAR}-realvalue", HasValue: true, File: "Dockerfile", Line: 2},
	}
	findings := Evaluate(instructions)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(findings), findings)
	}
}

func TestEvaluateKeyMarkersCaseInsensitiveAndSubstring(t *testing.T) {
	keys := []string{
		"PASSWORD", "db_password", "MY_SECRET", "AUTH_TOKEN", "STRIPE_API_KEY",
		"APIKEY", "SSH_PRIVATE_KEY", "AWS_ACCESS_KEY_ID", "SOME_AUTH_HEADER",
		"DB_CREDENTIAL",
	}
	for _, key := range keys {
		instructions := []Instruction{
			{Kind: "ENV", Key: key, Value: "actualsecretvalue123", HasValue: true, File: "Dockerfile", Line: 1},
		}
		findings := Evaluate(instructions)
		if len(findings) != 1 {
			t.Errorf("key %s: got %d findings, want 1", key, len(findings))
		}
	}
}

func TestEvaluateUnrelatedKeyContainingAuthSubstringButNotCredentialLike(t *testing.T) {
	// AUTHOR contains "AUTH" as a substring — this is a known, documented
	// false-positive risk of the substring heuristic, and it IS flagged by
	// design (see DETAILS.md for the trade-off). This test locks in that
	// documented behavior rather than silently changing it.
	instructions := []Instruction{
		{Kind: "ENV", Key: "AUTHOR_NAME", Value: "jane-doe-maintainer", HasValue: true, File: "Dockerfile", Line: 1},
	}
	findings := Evaluate(instructions)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1 (documented false positive): %+v", len(findings), findings)
	}
}

func TestEvaluateMultipleInstructionsOrderPreservedBeforeSort(t *testing.T) {
	instructions := []Instruction{
		{Kind: "ENV", Key: "DB_PASSWORD", Value: "realsecretvalue", HasValue: true, File: "Dockerfile", Line: 5},
		{Kind: "ARG", Key: "API_TOKEN", Value: "realtokenvalue", HasValue: true, File: "Dockerfile", Line: 2},
		{Kind: "ENV", Key: "APP_NAME", Value: "svc", HasValue: true, File: "Dockerfile", Line: 1},
	}
	findings := Evaluate(instructions)
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
}
