package main

import "testing"

func TestParseManifests_GatekeeperIgnore(t *testing.T) {
	data := readTestdata(t, "gatekeeper-ignore.yaml")
	m, err := ParseManifests(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Webhooks) != 1 {
		t.Fatalf("expected 1 webhook, got %d", len(m.Webhooks))
	}
	wh := m.Webhooks[0]
	if wh.Name != "validation.gatekeeper.sh" {
		t.Errorf("unexpected webhook name: %q", wh.Name)
	}
	if wh.ConfigKind != "ValidatingWebhookConfiguration" {
		t.Errorf("unexpected config kind: %q", wh.ConfigKind)
	}
	if wh.ConfigName != "gatekeeper-validating-webhook-configuration" {
		t.Errorf("unexpected config name: %q", wh.ConfigName)
	}
	if wh.FailurePolicyRaw != "Ignore" {
		t.Errorf("unexpected raw failurePolicy: %q", wh.FailurePolicyRaw)
	}
	if wh.EffectiveFailurePolicy() != "Ignore" {
		t.Errorf("unexpected effective failurePolicy: %q", wh.EffectiveFailurePolicy())
	}
}

func TestParseManifests_AbsentFailurePolicyDefaultsToFail(t *testing.T) {
	data := readTestdata(t, "kyverno-default-ignore.yaml")
	m, err := ParseManifests(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Webhooks) != 1 {
		t.Fatalf("expected 1 webhook, got %d", len(m.Webhooks))
	}
	wh := m.Webhooks[0]
	if wh.FailurePolicyRaw != "" {
		t.Errorf("expected raw failurePolicy to be absent, got %q", wh.FailurePolicyRaw)
	}
	if wh.EffectiveFailurePolicy() != "Fail" {
		t.Errorf("verified default for admissionregistration.k8s.io/v1 is Fail, got %q", wh.EffectiveFailurePolicy())
	}
}

func TestParseManifests_MultiDocument(t *testing.T) {
	data := readTestdata(t, "clean-multi.yaml")
	m, err := ParseManifests(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Webhooks) != 2 {
		t.Fatalf("expected 2 webhooks across both documents, got %d", len(m.Webhooks))
	}
}

func TestParseManifests_NoWebhooks(t *testing.T) {
	data := readTestdata(t, "no-webhooks.yaml")
	m, err := ParseManifests(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Webhooks) != 0 {
		t.Fatalf("expected 0 webhooks, got %d", len(m.Webhooks))
	}
}

func TestParseManifests_InvalidYAML(t *testing.T) {
	data := readTestdata(t, "invalid.yaml")
	_, err := ParseManifests(data)
	if err == nil {
		t.Fatal("expected an error parsing invalid YAML, got nil")
	}
}
