# crdshift — Usage Reference

## Installation

```bash
go install github.com/jay-tank/crdshift@latest
```

Or download a prebuilt binary from the GitHub Releases page once available.

## CLI

```bash
crdshift check <manifest.yaml> [--json]
```

- `<manifest.yaml>` — a Kubernetes CRD manifest declaring 2 or more entries
  under `spec.versions[]`, each with its own `schema.openAPIV3Schema`.
- `--json` — emit findings as a JSON array instead of human-readable text.

## Exit codes

- `0` — no unsafe migrations found.
- `1` — at least one blocker finding (CS001/CS002/CS003) was found. Use this
  in CI to gate a CRD version bump before it ships.
- `2` — usage error (bad arguments, file not found, invalid YAML).

## Detection rules (v0.1)

| Code | Rule | Why it's unsafe |
|---|---|---|
| CS001 | A field present in an older declared version is absent in a newer one | Objects already stored under the old version lose that field's data. |
| CS002 | A field is newly `required` in a newer version with no `default` | Objects stored under the old version won't have this field and will fail validation. |
| CS003 | A field exists in both versions at the same path but its `type` differs | Values already stored under the old type won't parse under the new schema. |

## What v0.1 does NOT check (by design)

- Fuzzy field-rename detection (planned for v0.2).
- Whether a Go conversion webhook (`conversion.Hub`/`Convertible`) actually
  handles a flagged change correctly — crdshift only reads the CRD manifest,
  never Go source or a live cluster.
- Any concern outside schema-evolution safety (RBAC, webhook TLS, admission
  policy, etc.).
