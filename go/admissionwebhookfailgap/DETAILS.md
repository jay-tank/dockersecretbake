# Details

## The gap

Kubernetes admission webhooks (`ValidatingWebhookConfiguration` and
`MutatingWebhookConfiguration`) each carry a `failurePolicy` per webhook
entry, with two allowed values:

- `Fail` — if the API server can't call the webhook (timeout, connection
  refused, TLS handshake failure, DNS failure, 5xx, etc.), the whole
  admission request is **rejected**.
- `Ignore` — the same failure is **swallowed**, and the request proceeds as
  if the webhook had allowed it.

For a webhook that exists purely to *enforce a policy* — block privileged
pods, require signed images, deny resources missing required labels —
`Ignore` means the enforcement layer has a silent bypass built in: anything
that makes the webhook's backing service briefly unreachable (a crashed
pod, a rolling upgrade, a network partition, a cert that just expired) also
makes every policy check it was supposed to run simply not happen, with no
error surfaced to the caller. This is a well-documented, real-world
Kubernetes gotcha, not a hypothetical.

## Verified default value (not assumed)

This mattered enough to verify rather than assume, since a wrong default
would make this tool actively wrong.

**Finding:** for `admissionregistration.k8s.io/v1` — the only served,
non-deprecated API version (the earlier `v1beta1` was removed in Kubernetes
1.22 and is no longer valid on any supported cluster) — the Kubernetes API
reference documents `failurePolicy` as defaulting to **`Fail`** when the
field is omitted from a webhook entry.

Sources:
- Kubernetes API reference for `admissionregistration.k8s.io/v1`
  (`ValidatingWebhookConfiguration`/`MutatingWebhookConfiguration`
  `webhooks[].failurePolicy`): documents the allowed values as `Ignore` or
  `Fail`, defaulting to `Fail`.
  https://pkg.go.dev/k8s.io/api/admissionregistration/v1
  https://dev-k8sref-io.web.app/docs/extend/validatingwebhookconfiguration-v1/
- Kubernetes "Dynamic Admission Control" docs, which describe
  `failurePolicy` semantics generally:
  https://kubernetes.io/docs/reference/access-authn-authz/extensible-admission-controllers/

Because of this, `admissionwebhookfailgap` treats an **absent**
`failurePolicy` under `apiVersion: admissionregistration.k8s.io/v1` as
resolving to `Fail`, not `Ignore` — an absent field is *not* flagged. Only
an **explicit** `failurePolicy: Ignore` triggers a finding. This is the
correct, spec-accurate behavior; a tool that assumed the wrong default here
would generate false positives on every well-formed manifest that simply
omits the field (a common, valid style choice once a cluster only runs v1).

Separately, and worth calling out honestly: **OPA Gatekeeper's own shipped
manifests set `failurePolicy: Ignore` explicitly** on its
`gatekeeper-validating-webhook-configuration` by default, specifically
because Gatekeeper's webhook historically runs as a single replica and the
project judged fail-open safer than risking control-plane-wide outages
during upgrades — Gatekeeper's own documentation acknowledges this
trade-off and says the default is expected to move to fail-closed once
availability improves (https://open-policy-agent.github.io/gatekeeper/website/docs/failing-closed/).
This is exactly the scenario AW001 is designed to catch and flag for a
human decision — it is a real, currently-shipping default in a widely-used
policy engine, not a strawman.

## Security-critical name heuristic — exact rules and honest limits

`admissionwebhookfailgap` cannot inspect what a webhook's backend actually
enforces — it only sees the manifest text. It classifies a webhook as
security-critical (AW001, blocker) if the webhook entry's own `name` field,
or its parent `ValidatingWebhookConfiguration`/`MutatingWebhookConfiguration`
object's `metadata.name`, contains (case-insensitively) any of:

`gatekeeper`, `kyverno`, `policy-controller`, `policy.sigstore.dev`,
`cosign`, `policy`, `security`, `opa`, `pss`

This covers OPA Gatekeeper (`validation.gatekeeper.sh`, and its config is
literally named `gatekeeper-validating-webhook-configuration`), Kyverno
(`*.kyverno.svc`), Sigstore/cosign's policy-controller, and generic
policy/security/Pod-Security-Standards naming conventions.

**Real limits, stated honestly:**
- A custom-built or oddly-named policy enforcer that doesn't match any of
  these substrings will be misclassified as AW002 (warning) instead of
  AW001 (blocker) — the tool has no way to know its actual purpose.
- Conversely, a webhook that happens to have "policy" or "security" in its
  name but does something unrelated to enforcement (e.g. a
  `network-policy-labeler` mutating webhook that just adds labels) would be
  over-classified as AW001. This is a deliberate false-positive-over-false-
  negative trade-off for a security tool — a human reviewing an AW001
  finding and concluding "this one's fine, it's not actually
  enforcement" costs a few seconds; a missed AW001 on a real policy gate
  costs much more.
- The heuristic is manifest-text-only. It never contacts a cluster, never
  resolves `clientConfig.service` to a live backend, and cannot see what
  code the webhook's server actually runs.

## Prior-art check (verified via WebSearch, not assumed)

Checked whether kube-linter, Polaris, or Kubescape already have this
specific rule — a dedicated check for `failurePolicy: Ignore` on
admission webhook configurations, distinguishing security-critical webhooks
from best-effort ones:

- **Polaris**: ships ~30 built-in policies for workload configuration
  (resource limits, security contexts, image tags, etc.) — its
  documentation and rule catalog do not include a rule for admission
  webhook `failurePolicy`. Polaris checks *workloads*, not
  `ValidatingWebhookConfiguration`/`MutatingWebhookConfiguration` objects
  at all, as far as could be found via its published docs.
- **kube-linter**: its published check catalog (config validation for
  Deployments, Services, RBAC, etc.) has no rule targeting admission
  webhook `failurePolicy` either.
- **Kubescape**: no documented control in its published rule library
  specifically evaluates `failurePolicy` on admission webhook
  configurations.

No dedicated static CLI rule doing exactly this — flagging
`failurePolicy: Ignore` (explicit or defaulted) on a security-critical-
named admission webhook — was found in these three tools' documented rule
catalogs. This is reported honestly: absence of a documented rule in
published docs is evidence, not proof, that none of these tools has ever
covered this case in an undocumented or newer release; if one is later
found to cover it, that should be noted here rather than treated as a
reason this tool has no value (the verified-default correctness and the
detailed bypass-mechanism messaging are still useful on their own).
