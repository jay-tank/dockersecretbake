package main

import (
	"strings"
	"testing"
)

func TestRenderText_NoFindings(t *testing.T) {
	got := RenderText(nil)
	if got != "No admission webhook failurePolicy gaps found." {
		t.Errorf("unexpected clean message: %q", got)
	}
}

func TestRenderText_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "AW001", Severity: Blocker, ConfigKind: "ValidatingWebhookConfiguration", ConfigName: "gatekeeper-validating-webhook-configuration", Webhook: "validation.gatekeeper.sh", Message: "test message"},
	}
	got := RenderText(findings)
	if !strings.Contains(got, "AW001") || !strings.Contains(got, "validation.gatekeeper.sh") {
		t.Errorf("expected output to mention AW001 and the webhook name, got: %s", got)
	}
}

func TestRenderJSON_EmptyIsArray(t *testing.T) {
	got, err := RenderJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(got) != "[]" {
		t.Errorf("expected empty JSON array, got: %s", got)
	}
}

func TestRenderJSON_WithFindings(t *testing.T) {
	findings := []Finding{
		{Code: "AW002", Severity: Warning, ConfigKind: "MutatingWebhookConfiguration", ConfigName: "sidecar-injector-webhook-cfg", Webhook: "sidecar-injector.example.com", Message: "test"},
	}
	got, err := RenderJSON(findings)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"code": "AW002"`) {
		t.Errorf("expected JSON to contain code AW002, got: %s", got)
	}
}
