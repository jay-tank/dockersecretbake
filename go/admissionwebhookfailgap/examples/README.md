# Examples

See `sample-manifests.yaml` for a combined example. Individual scenario
fixtures used by the test suite live under `../testdata/`:

- `gatekeeper-ignore.yaml` — AW001 (blocker): Gatekeeper's own validating
  webhook with `failurePolicy: Ignore`.
- `gatekeeper-fail.yaml` — clean: the same webhook hardened to `Fail`.
- `kyverno-default-ignore.yaml` — clean: a Kyverno-style webhook with
  `failurePolicy` absent, which resolves to the verified `Fail` default.
- `kyverno-explicit-ignore.yaml` — AW001 (blocker): the same webhook with
  `failurePolicy: Ignore` explicit.
- `sidecar-injector-ignore.yaml` — AW002 (warning): a non-critical-named
  sidecar-injector mutating webhook with `failurePolicy: Ignore` — a
  legitimate, common use of `Ignore`.
- `clean-multi.yaml` — clean: a multi-document manifest with both a
  validating and a mutating webhook, both correctly set to `Fail`.
- `no-webhooks.yaml` — clean, informational: no webhook configurations at
  all (exit 0, not an error).

Run any of them:

```bash
admissionwebhookfailgap check ../testdata/gatekeeper-ignore.yaml
```
