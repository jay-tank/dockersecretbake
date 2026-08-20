package main

import "testing"

func findCode(findings []Finding, code string) *Finding {
	for i := range findings {
		if findings[i].Code == code {
			return &findings[i]
		}
	}
	return nil
}

func TestCheckManifest_NamespaceWithoutAnyPolicy(t *testing.T) {
	m := mustParse(t, "testdata/no-policy-namespace.yaml")
	findings := CheckManifest(m)

	if f := findCode(findings, "NG001"); f == nil {
		t.Fatalf("expected NG001, got %+v", findings)
	} else if f.Severity != Blocker {
		t.Errorf("expected NG001 to be a blocker, got %s", f.Severity)
	}

	// The Service in this fixture is a red herring for NG002: since the
	// namespace has zero policies at all, NG001 already covers it and NG002
	// would be redundant noise — but our rule set is independent per-check,
	// so NG002 fires too. That's fine: both findings are true statements
	// about the same underlying gap.
}

func TestCheckManifest_UncoveredService(t *testing.T) {
	m := mustParse(t, "testdata/uncovered-service.yaml")
	findings := CheckManifest(m)

	f := findCode(findings, "NG002")
	if f == nil {
		t.Fatalf("expected NG002, got %+v", findings)
	}
	if f.Object != "service/api" {
		t.Errorf("expected finding for service/api, got %s", f.Object)
	}
	if findCode(findings, "NG001") != nil {
		t.Errorf("did not expect NG001: namespace has NetworkPolicies")
	}
}

func TestCheckManifest_DeadPolicy(t *testing.T) {
	m := mustParse(t, "testdata/dead-policy.yaml")
	findings := CheckManifest(m)

	f := findCode(findings, "NG003")
	if f == nil {
		t.Fatalf("expected NG003, got %+v", findings)
	}
	if f.Object != "networkpolicy/allow-legacy" {
		t.Errorf("expected finding for allow-legacy, got %s", f.Object)
	}
	if f.Severity != Warning {
		t.Errorf("expected NG003 to be a warning, got %s", f.Severity)
	}
	if findCode(findings, "NG002") != nil {
		t.Errorf("did not expect NG002: no Service in this fixture")
	}
}

func TestCheckManifest_Clean(t *testing.T) {
	m := mustParse(t, "testdata/clean.yaml")
	findings := CheckManifest(m)

	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckManifest_EmptyPodSelectorIsDefaultDenyNotDead(t *testing.T) {
	m := mustParse(t, "testdata/default-deny-namespace.yaml")
	findings := CheckManifest(m)

	if len(findings) != 0 {
		t.Fatalf("expected no findings for a valid default-deny policy, got %+v", findings)
	}
}

func TestCheckManifest_ServiceCoveredByEmptyPodSelector(t *testing.T) {
	// Regression test: an empty NetworkPolicy podSelector ({}) means "select
	// all pods in the namespace" per real Kubernetes semantics, so a Service
	// whose pods fall under such a policy is covered and must NOT trigger
	// NG002.
	m := mustParse(t, "testdata/service-covered-by-empty-selector.yaml")
	findings := CheckManifest(m)

	if f := findCode(findings, "NG002"); f != nil {
		t.Fatalf("did not expect NG002 for a service covered by an empty-podSelector policy, got %+v", f)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings at all, got %+v", findings)
	}
}

func TestSelectorMatches(t *testing.T) {
	cases := []struct {
		name     string
		selector map[string]string
		labels   map[string]string
		want     bool
	}{
		{"empty selector matches nothing", nil, map[string]string{"app": "x"}, false},
		{"exact match", map[string]string{"app": "x"}, map[string]string{"app": "x"}, true},
		{"missing label", map[string]string{"app": "x"}, map[string]string{"other": "y"}, false},
		{"partial mismatch", map[string]string{"app": "x", "tier": "web"}, map[string]string{"app": "x", "tier": "db"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := selectorMatches(c.selector, c.labels); got != c.want {
				t.Errorf("selectorMatches(%v, %v) = %v, want %v", c.selector, c.labels, got, c.want)
			}
		})
	}
}
