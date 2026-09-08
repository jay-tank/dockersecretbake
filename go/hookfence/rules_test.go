package main

import (
	"os"
	"path/filepath"
	"testing"
)

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("reading testdata/%s: %v", name, err)
	}
	return data
}

func TestCheckManifest_GatekeeperIgnoreIsAW001(t *testing.T) {
	m, err := ParseManifests(readTestdata(t, "gatekeeper-ignore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckManifest(m)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "AW001" {
		t.Errorf("expected AW001, got %s", findings[0].Code)
	}
	if findings[0].Severity != Blocker {
		t.Errorf("expected blocker severity, got %s", findings[0].Severity)
	}
}

func TestCheckManifest_GatekeeperFailIsClean(t *testing.T) {
	m, err := ParseManifests(readTestdata(t, "gatekeeper-fail.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckManifest(m)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %d: %+v", len(findings), findings)
	}
}

func TestCheckManifest_KyvernoAbsentFailurePolicyResolvesToFailAndIsClean(t *testing.T) {
	m, err := ParseManifests(readTestdata(t, "kyverno-default-ignore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckManifest(m)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings (absent failurePolicy resolves to the verified Fail default), got %d: %+v", len(findings), findings)
	}
}

func TestCheckManifest_KyvernoExplicitIgnoreIsAW001(t *testing.T) {
	m, err := ParseManifests(readTestdata(t, "kyverno-explicit-ignore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckManifest(m)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "AW001" {
		t.Errorf("expected AW001, got %s", findings[0].Code)
	}
}

func TestCheckManifest_SidecarInjectorIgnoreIsAW002(t *testing.T) {
	m, err := ParseManifests(readTestdata(t, "sidecar-injector-ignore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckManifest(m)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Code != "AW002" {
		t.Errorf("expected AW002, got %s", findings[0].Code)
	}
	if findings[0].Severity != Warning {
		t.Errorf("expected warning severity, got %s", findings[0].Severity)
	}
}

func TestCheckManifest_CleanMultiIsClean(t *testing.T) {
	m, err := ParseManifests(readTestdata(t, "clean-multi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	findings := CheckManifest(m)
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %d: %+v", len(findings), findings)
	}
}

func TestIsSecurityCritical(t *testing.T) {
	cases := []struct {
		wh   Webhook
		want bool
	}{
		{Webhook{Name: "validation.gatekeeper.sh"}, true},
		{Webhook{Name: "validate-policy.kyverno.svc"}, true},
		{Webhook{Name: "policy.sigstore.dev"}, true},
		{Webhook{ConfigName: "gatekeeper-validating-webhook-configuration"}, true},
		{Webhook{Name: "pss-baseline-enforcer.example.com"}, true},
		{Webhook{Name: "sidecar-injector.example.com"}, false},
		{Webhook{Name: "label-mutator.example.com"}, false},
	}
	for _, c := range cases {
		if got := isSecurityCritical(c.wh); got != c.want {
			t.Errorf("isSecurityCritical(%+v) = %v, want %v", c.wh, got, c.want)
		}
	}
}
