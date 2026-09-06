# admissionwebhookfailgap

A static analyzer for Kubernetes `ValidatingWebhookConfiguration` and
`MutatingWebhookConfiguration` manifests that flags security-critical
admission webhooks configured to **fail open** — a `failurePolicy` of
`Ignore` that silently lets requests through if the webhook's backing
service ever becomes unreachable.

## The problem

`failurePolicy: Ignore` means: if the API server can't reach the webhook —
because its pod crashed, the network partitioned, it's mid-rollout, or its
TLS certificate expired — the request is **allowed through without the
policy check ever running**. For a policy-enforcement webhook (OPA
Gatekeeper, Kyverno, an image-signing/admission-control gate, a Pod Security
Standards enforcer), that means your entire enforcement layer can be
defeated just by the webhook going down for a moment — exactly when
something is already going wrong in the cluster. See [DETAILS.md](DETAILS.md)
for the verified Kubernetes default-value research and prior-art check.

## Install

```bash
go install github.com/jay-tank/admissionwebhookfailgap@latest
```

Or build from source:

```bash
git clone https://github.com/jay-tank/admissionwebhookfailgap
cd admissionwebhookfailgap
CGO_ENABLED=0 go build -o admissionwebhookfailgap .
```

## Usage

```bash
admissionwebhookfailgap check <manifest.yaml|dir> [--json] [--strict]
```

```bash
$ admissionwebhookfailgap check testdata/gatekeeper-ignore.yaml
Found 1 admission webhook failurePolicy gap(s):

  [AW001] (blocker) ValidatingWebhookConfiguration/gatekeeper-validating-webhook-configuration webhook "validation.gatekeeper.sh": webhook "validation.gatekeeper.sh" in ValidatingWebhookConfiguration "gatekeeper-validating-webhook-configuration" explicitly set failurePolicy: Ignore — its name suggests it enforces a security-critical policy ...
```

See [docs/USAGE.md](docs/USAGE.md) for the full CLI reference, exit codes,
and CI integration examples.

## Findings

| Code | Severity | Meaning |
| --- | --- | --- |
| AW001 | blocker | A security-critical-named webhook (Gatekeeper/Kyverno/policy-controller/OPA/PSS-style naming) has `failurePolicy: Ignore` |
| AW002 | warning | A non-critical or unclassifiable webhook has `failurePolicy: Ignore` — often legitimate (e.g. a best-effort sidecar injector), but worth a human glance |

## Exit codes

- `0` — clean (or `--strict` not passed and only AW002 findings exist)
- `1` — an AW001 finding exists, or `--strict` was passed and an AW002 finding exists
- `2` — usage error (file/directory not found, invalid YAML). A manifest
  with no webhook configurations at all is treated as a clean informational
  case (exit `0`), not an error.

## License

MIT — see [LICENSE](LICENSE).
