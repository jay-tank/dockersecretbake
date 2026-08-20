package main

import "testing"

func res(kind, ns, name string, data map[string]interface{}) Resource {
	return Resource{APIVersion: "v1", Kind: kind, Namespace: ns, Name: name, Data: data}
}

func TestCompareDetectsDrift(t *testing.T) {
	desired := []Resource{
		res("Deployment", "ns", "app", map[string]interface{}{
			"spec": map[string]interface{}{"replicas": 3},
		}),
	}
	live := []Resource{
		res("Deployment", "ns", "app", map[string]interface{}{
			"spec": map[string]interface{}{"replicas": 5},
		}),
	}
	findings := Compare(desired, live, Options{})
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	f := findings[0]
	if f.Rule != RuleDrifted || f.Severity != SeverityBlocker {
		t.Errorf("unexpected finding: %+v", f)
	}
	if len(f.Changes) != 1 || f.Changes[0].Path != "spec.replicas" {
		t.Errorf("unexpected changes: %+v", f.Changes)
	}
}

func TestCompareNoDriftWhenIdentical(t *testing.T) {
	desired := []Resource{res("ConfigMap", "ns", "cm", map[string]interface{}{"data": map[string]interface{}{"a": "1"}})}
	live := []Resource{res("ConfigMap", "ns", "cm", map[string]interface{}{"data": map[string]interface{}{"a": "1"}})}
	findings := Compare(desired, live, Options{})
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCompareIgnoresLiveOnlyFields(t *testing.T) {
	// Admission-controller-injected/defaulted fields present only on the live
	// side must never be reported as drift.
	desired := []Resource{res("Pod", "ns", "p", map[string]interface{}{
		"spec": map[string]interface{}{"containers": []interface{}{"c1"}},
	})}
	live := []Resource{res("Pod", "ns", "p", map[string]interface{}{
		"spec": map[string]interface{}{
			"containers":    []interface{}{"c1"},
			"schedulerName": "default-scheduler", // injected, not declared
		},
	})}
	findings := Compare(desired, live, Options{})
	if len(findings) != 0 {
		t.Fatalf("expected no findings for live-only fields, got %+v", findings)
	}
}

func TestCompareMissingResource(t *testing.T) {
	desired := []Resource{res("Deployment", "ns", "gone", nil)}
	findings := Compare(desired, nil, Options{})
	if len(findings) != 1 || findings[0].Rule != RuleMissing || findings[0].Severity != SeverityWarn {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}

func TestCompareOrphanedOnlyWithStrict(t *testing.T) {
	live := []Resource{res("Service", "ns", "orphan", nil)}

	findings := Compare(nil, live, Options{Strict: false})
	if len(findings) != 0 {
		t.Fatalf("expected no findings without --strict, got %+v", findings)
	}

	findings = Compare(nil, live, Options{Strict: true})
	if len(findings) != 1 || findings[0].Rule != RuleOrphaned || findings[0].Severity != SeverityInfo {
		t.Fatalf("unexpected findings with --strict: %+v", findings)
	}
}

func TestCompareIsSortedDeterministically(t *testing.T) {
	desired := []Resource{
		res("Deployment", "ns", "zeta", map[string]interface{}{"spec": map[string]interface{}{"x": 1}}),
		res("Deployment", "ns", "alpha", map[string]interface{}{"spec": map[string]interface{}{"x": 1}}),
	}
	live := []Resource{
		res("Deployment", "ns", "zeta", map[string]interface{}{"spec": map[string]interface{}{"x": 2}}),
		res("Deployment", "ns", "alpha", map[string]interface{}{"spec": map[string]interface{}{"x": 2}}),
	}
	findings := Compare(desired, live, Options{})
	if len(findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(findings))
	}
	if findings[0].Name != "alpha" || findings[1].Name != "zeta" {
		t.Errorf("expected alphabetical order by key, got %s, %s", findings[0].Name, findings[1].Name)
	}
}
