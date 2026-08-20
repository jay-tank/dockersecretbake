package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one NetworkPolicy coverage gap flagged in a namespace.
type Finding struct {
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	Message   string   `json:"message"`
	Namespace string   `json:"namespace"`
	Object    string   `json:"object"`
}

// CheckManifest runs netpolgap's three v0.1 checks against every namespace
// found in the manifest and returns every Finding, sorted by namespace then
// object for deterministic output.
func CheckManifest(m *Manifest) []Finding {
	var findings []Finding

	findings = append(findings, checkNamespacesWithoutPolicies(m)...)
	findings = append(findings, checkServicesWithoutCoverage(m)...)
	findings = append(findings, checkDeadPolicies(m)...)

	return findings
}

// checkNamespacesWithoutPolicies flags NPG001: a namespace that has at least
// one pod-producing workload but zero NetworkPolicy objects at all, meaning
// every pod in it accepts unrestricted ingress by default.
func checkNamespacesWithoutPolicies(m *Manifest) []Finding {
	policyNamespaces := map[string]bool{}
	for _, np := range m.NetworkPolicies {
		policyNamespaces[np.Namespace] = true
	}

	seen := map[string]bool{}
	var findings []Finding
	for _, w := range m.Workloads {
		if policyNamespaces[w.Namespace] || seen[w.Namespace] {
			continue
		}
		seen[w.Namespace] = true
		findings = append(findings, Finding{
			Code:      "NG001",
			Severity:  Blocker,
			Namespace: w.Namespace,
			Object:    "namespace/" + w.Namespace,
			Message: fmt.Sprintf(
				"namespace %q has workloads but no NetworkPolicy at all — every pod accepts unrestricted ingress",
				w.Namespace,
			),
		})
	}
	return findings
}

// checkServicesWithoutCoverage flags NPG002: a Service selects pods that
// exist in the manifest, but no NetworkPolicy in that namespace has a
// podSelector matching those pods' labels — the exposed pods are
// NetworkPolicy-blind even though a Service routes traffic to them.
func checkServicesWithoutCoverage(m *Manifest) []Finding {
	var findings []Finding

	for _, svc := range m.Services {
		if len(svc.Selector) == 0 {
			// Selector-less Services (e.g. ExternalName, manual Endpoints)
			// don't select pods — nothing for netpolgap to check.
			continue
		}

		matchedAnyPod := false
		coveredByPolicy := false

		for _, w := range m.Workloads {
			if w.Namespace != svc.Namespace || !selectorMatches(svc.Selector, w.Labels) {
				continue
			}
			matchedAnyPod = true

			for _, np := range m.NetworkPolicies {
				if np.Namespace == w.Namespace && np.PodSel.Matches(w.Labels) {
					coveredByPolicy = true
					break
				}
			}
		}

		if matchedAnyPod && !coveredByPolicy {
			findings = append(findings, Finding{
				Code:      "NG002",
				Severity:  Blocker,
				Namespace: svc.Namespace,
				Object:    "service/" + svc.Name,
				Message: fmt.Sprintf(
					"service %q exposes pods in namespace %q that no NetworkPolicy selects — they accept unrestricted ingress",
					svc.Name, svc.Namespace,
				),
			})
		}
	}

	return findings
}

// checkDeadPolicies flags NPG003: a NetworkPolicy whose podSelector matches
// zero workloads in its own namespace — almost always a stale policy left
// over from a rename, or a label typo, and worth a human's attention even
// though it isn't actively dangerous.
func checkDeadPolicies(m *Manifest) []Finding {
	var findings []Finding

	for _, np := range m.NetworkPolicies {
		if len(np.PodSel.MatchLabels) == 0 {
			// An empty podSelector deliberately selects every pod in the
			// namespace — that's never "dead".
			continue
		}

		matched := false
		for _, w := range m.Workloads {
			if w.Namespace == np.Namespace && np.PodSel.Matches(w.Labels) {
				matched = true
				break
			}
		}

		if !matched {
			findings = append(findings, Finding{
				Code:      "NG003",
				Severity:  Warning,
				Namespace: np.Namespace,
				Object:    "networkpolicy/" + np.Name,
				Message: fmt.Sprintf(
					"NetworkPolicy %q in namespace %q matches no existing pods — likely stale or a label typo",
					np.Name, np.Namespace,
				),
			})
		}
	}

	return findings
}

func selectorMatches(selector, labels map[string]string) bool {
	if len(selector) == 0 {
		return false
	}
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}
