# crdshift — Design Details

## Why this exists

Kubernetes CRDs declare multiple API versions, each with its own OpenAPI
schema. Existing tooling (kubeconform, chart-testing, operator-sdk,
kubebuilder) validates schema structure or scaffolds operator code, but none
of it statically flags whether a CRD's version-to-version schema evolution
is safe for objects *already persisted* under an older version. Verified via
research at design time — no dedicated OSS tool does this.

## Architecture — five files, pipeline order

1. **`parse.go`** — reads a CRD manifest YAML into a `CRDManifest` struct
   (`spec.versions[]`, each with its `openAPIV3Schema`). Pure parsing.
2. **`diff.go`** — walks two schema trees field-by-field (recursing through
   nested `properties`), producing a flat, domain-agnostic list of
   `FieldChange`s: added, removed, type-changed, required-added.
3. **`rules.go`** — the three v0.1 rules (CS001/CS002/CS003), each
   interpreting the differ's raw output through Kubernetes CRD storage
   semantics — this is where the actual differentiator lives, not in the
   diffing mechanism itself.
4. **`report.go`** — orchestrates diffing every consecutive declared version
   pair in a manifest, and renders findings as text or JSON.
5. **`main.go`** — CLI entry point (`crdshift check <manifest.yaml>
   [--json]`), exits 1 on any blocker finding.

## Differentiator vs. a generic schema-diff tool

A generic OpenAPI/JSON-schema diff tool reports structural differences with
equal weight and no domain framing. `crdshift` is opinionated specifically
about what a schema change means for objects *already stored* under an
older CRD version — every finding is phrased in terms of what breaks for
existing data, not just "here's a diff."

## Testing

Pure-function unit tests for `parse.go`/`diff.go`/`rules.go`/`report.go`
using Go's standard `testing` package and `testdata/` fixtures — no cluster,
no network. `main.go`'s `run()` function is tested directly (not via
subprocess) against fixture manifests, asserting both output content and
exit codes.

## Explicitly out of scope for v0.1

- Fuzzy field-rename detection (a field disappears and a similar one
  appears) — a genuine heuristic with real false-positive risk, deferred to
  v0.2 rather than diluting a v0.1 built on deterministic checks.
- Parsing or verifying actual Go conversion-webhook source
  (`conversion.Hub`/`Convertible` implementations).
- Any live-cluster or etcd introspection.
