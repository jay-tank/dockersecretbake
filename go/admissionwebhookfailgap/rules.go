package main

import (
	"fmt"
	"strings"
)

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one failurePolicy gap flagged on a webhook entry.
type Finding struct {
	Code       string   `json:"code"`
	Severity   Severity `json:"severity"`
	Message    string   `json:"message"`
	ConfigKind string   `json:"configKind"`
	ConfigName string   `json:"configName"`
	Webhook    string   `json:"webhook"`
}

// securityCriticalPatterns are substrings of a webhook entry's own "name"
// field (e.g. "validation.gatekeeper.sh") that this heuristic treats as
// evidence the webhook enforces a security-critical policy: OPA Gatekeeper,
// Kyverno, Sigstore/cosign's policy-controller, and generic
// policy/security/Pod-Security-Standards naming. This is a heuristic on
// NAMING ONLY — it cannot inspect what a webhook's backend actually does,
// so it can both miss custom-named policy enforcers and (rarely) flag a
// webhook that merely has a matching name but does something unrelated. See
// DETAILS.md for the honest limits of this heuristic.
var securityCriticalPatterns = []string{
	"gatekeeper",
	"kyverno",
	"policy-controller", // Sigstore/cosign policy-controller
	"policy.sigstore.dev",
	"cosign",
	"policy",
	"security",
	"opa",
	"pss", // Pod Security Standards
}

// isSecurityCritical applies the name-pattern heuristic described above to a
// webhook entry's own name and its parent config's name (Gatekeeper's own
// ValidatingWebhookConfiguration is literally named
// "gatekeeper-validating-webhook-configuration", so checking both catches
// cases where the informative name lives on the parent object rather than
// the individual webhook entry).
func isSecurityCritical(w Webhook) bool {
	haystack := strings.ToLower(w.Name + " " + w.ConfigName)
	for _, pat := range securityCriticalPatterns {
		if strings.Contains(haystack, pat) {
			return true
		}
	}
	return false
}

// CheckManifest runs admissionwebhookfailgap's v0.1 checks against every
// webhook entry found in the manifest and returns every Finding, sorted for
// deterministic output.
func CheckManifest(m *Manifest) []Finding {
	var findings []Finding

	for _, w := range m.Webhooks {
		if w.EffectiveFailurePolicy() != "Ignore" {
			continue
		}

		how := "explicitly set failurePolicy: Ignore"
		if w.FailurePolicyRaw == "" {
			how = "failurePolicy is absent, which defaults to Ignore in this parsed configuration"
		}

		if isSecurityCritical(w) {
			findings = append(findings, Finding{
				Code:       "AW001",
				Severity:   Blocker,
				ConfigKind: w.ConfigKind,
				ConfigName: w.ConfigName,
				Webhook:    w.Name,
				Message: fmt.Sprintf(
					"webhook %q in %s %q %s — its name suggests it enforces a security-critical policy (Gatekeeper/Kyverno/policy-controller/OPA/PSS-style naming), "+
						"so if the webhook's backing service becomes unreachable for ANY reason (a crashed pod, a network partition, a scaling event, an expired certificate) "+
						"the API server will SILENTLY ALLOW the request through without the policy check ever running — the entire policy-enforcement layer can be "+
						"defeated just by the webhook becoming temporarily unavailable, exactly when things are already going wrong",
					w.Name, w.ConfigKind, w.ConfigName, how,
				),
			})
			continue
		}

		findings = append(findings, Finding{
			Code:       "AW002",
			Severity:   Warning,
			ConfigKind: w.ConfigKind,
			ConfigName: w.ConfigName,
			Webhook:    w.Name,
			Message: fmt.Sprintf(
				"webhook %q in %s %q %s — its purpose could not be confidently classified as security-critical from its name, but Ignore is rarely the "+
					"right default for any admission webhook that matters; if this is a genuinely best-effort webhook (e.g. a sidecar injector that's fine "+
					"to skip when unavailable), this warning can be safely dismissed",
				w.Name, w.ConfigKind, w.ConfigName, how,
			),
		})
	}

	return findings
}
