# Usage

```
admissionwebhookfailgap check <manifest.yaml|dir> [--json] [--strict]
```

## Arguments

- `<manifest.yaml|dir>` — a single YAML file (which may contain multiple
  `---`-separated documents), or a directory. When a directory is given,
  every `*.yaml`/`*.yml` file under it (recursively) is read and concatenated
  before parsing.

## Flags

- `--json` — emit findings as an indented JSON array instead of human-readable text.
- `--strict` — also exit non-zero (`1`) when only AW002 (warning) findings exist. Without `--strict`, AW002 findings are printed but exit `0`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Clean — no findings, or only AW002 findings without `--strict` |
| `1` | At least one AW001 (blocker) finding, or an AW002 finding with `--strict` |
| `2` | Usage error: the path doesn't exist, or the YAML failed to parse. A manifest with zero `ValidatingWebhookConfiguration`/`MutatingWebhookConfiguration` objects (or zero `webhooks[]` entries within them) is **not** an error — it's a clean, informational case (exit `0`). |

## Examples

Check a single manifest, human-readable output:

```bash
admissionwebhookfailgap check webhook-configs.yaml
```

Check every manifest under a directory, JSON output for tooling:

```bash
admissionwebhookfailgap check ./k8s/admission/ --json
```

Fail CI on any finding, including low-confidence AW002 warnings:

```bash
admissionwebhookfailgap check ./k8s/admission/ --strict
```

## CI integration (GitHub Actions example)

```yaml
- name: Check admission webhook failurePolicy
  run: |
    go install github.com/jay-tank/admissionwebhookfailgap@latest
    admissionwebhookfailgap check ./k8s/admission/
```

The job fails only when a security-critical webhook (AW001) is found to fail
open. Add `--strict` to also fail on lower-confidence AW002 warnings once
your manifests are clean of those too.

## What is (and isn't) checked

- Recognized kinds: `ValidatingWebhookConfiguration`, `MutatingWebhookConfiguration`.
- Recognized fields per `webhooks[]` entry: `name`, `failurePolicy`.
- The tool does not call the Kubernetes API, does not resolve
  `clientConfig.service` to a live Service/Deployment, and does not check
  whether the webhook is actually reachable at scan time — it is a pure,
  offline static analysis of the manifest text.
- The security-critical classification is a **name-based heuristic only**
  (see [../DETAILS.md](../DETAILS.md) for its exact rules and honest limits)
  — it cannot inspect what a webhook's backend actually enforces.
