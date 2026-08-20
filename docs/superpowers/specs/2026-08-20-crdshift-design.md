# crdshift — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay, pending implementation plan

## Problem

Kubernetes CRDs declare multiple API versions in `spec.versions[]`, each with
its own `openAPIV3Schema`. When a CRD's schema evolves between versions, some
changes are safe (adding an optional field) and some are breaking for objects
*already persisted in etcd* under the older schema — a field removed, a new
required field with no default, or a field whose type changed. Existing
tooling (kubeconform, chart-testing, operator-sdk, kubebuilder) validates
schema structure or scaffolds operators, but none of it statically flags
*this specific migration-safety class* before the version bump ships.
Verified via web research (2026-08-20): no dedicated OSS tool does this.

## Goal

Ship `crdshift` v0.1, a single static Go binary that reads a CRD manifest,
compares its declared schema versions pairwise, and flags unsafe migrations
as CI-gating blockers — before existing stored objects break.

## Scope (v0.1)

**In scope — three deterministic, high-confidence checks, all blockers:**
- **CS001** — a field present in an older declared version is absent in a
  newer one (field removed; objects stored under the old version lose data).
- **CS002** — a field is newly `required` in a newer version with no
  `default` set (objects stored under the old version fail validation).
- **CS003** — a field exists in both versions at the same path but its
  `type` differs (stored values under the old type won't parse/validate).

Input: a single CRD manifest YAML containing multiple `spec.versions[]`
entries (the real-world shape of a versioned CRD) — no external "before"
file needed, no live cluster/etcd access, no Go conversion-webhook source
parsing.

Output: human-readable by default, `--json` for CI/tooling integration.
Exit code 1 if any blocker found, 0 otherwise.

**Explicitly out of scope for v0.1** (documented, not silently missing):
- Fuzzy field-rename detection (a field disappears and a similar one
  appears) — deferred to v0.2; this is inherently a heuristic with real
  false-positive risk and shouldn't dilute a v0.1 built on deterministic
  checks.
- Parsing/verifying the actual Go conversion-webhook source
  (`conversion.Hub`/`Convertible` implementations) to check whether a
  flagged change already has correct conversion logic — a much larger
  undertaking (Go AST analysis of arbitrary user code), explicitly deferred.
- Any live-cluster or etcd introspection — this is a pure static-manifest
  tool, matching the zero-dependency pattern of the existing Go utility
  catalog.
- Mastercard-equivalent scope creep: no other CRD concerns (RBAC, webhook
  TLS config, admission policy) — schema-evolution safety only.

## Architecture

Five small, single-purpose files, in pipeline order:

1. **`parse.go`** — reads a CRD manifest YAML (stdlib-equivalent YAML
   parsing), extracts each `spec.versions[]` entry's name and
   `schema.openAPIV3Schema` into a Go struct. Pure parsing, no validation
   logic here.
2. **`diff.go`** — walks two schemas field-by-field (recursively through
   nested `properties`), producing a flat list of `FieldChange` entries:
   `added`, `removed`, `type-changed`, `required-added`. Pure function of
   two schema structs in, a diff list out — no knowledge of what's "unsafe."
3. **`rules.go`** — the three v0.1 rules (CS001/CS002/CS003), each a pure
   function consuming the differ's output and producing `Finding` structs
   (code, severity, message, field path). This is where the
   safety-*framing* differentiator lives — the same raw diff a generic tool
   would show, but interpreted through "what happens to already-persisted
   objects."
4. **`report.go`** — aggregates findings across every consecutive version
   pair declared in the manifest; renders human-readable text or `--json`.
5. **`main.go`** — CLI entry point: `crdshift check <manifest.yaml>
   [--json]`. Exits 1 if any blocker finding exists, 0 otherwise — matches
   the existing Go utility catalog's CI-gate convention.

## Differentiator vs. a generic schema-diff tool

A generic OpenAPI/JSON-schema diff tool reports structural differences with
equal weight and no domain framing. `crdshift` is opinionated specifically
about **Kubernetes CRD storage semantics**: it knows a `required`-without-
`default` addition is harmless for a brand-new CRD but breaking for one with
existing stored objects, and every finding is phrased in terms of "what
happens to already-persisted objects" — not just "here's a diff." That
framing, not the diffing mechanism, is the actual differentiator.

## Testing

- `parse.go`/`diff.go`/`rules.go`: pure-function unit tests against fixture
  CRD YAML files under `testdata/` — deterministic, no network, no cluster.
- End-to-end CLI test: run the built binary against a fixture manifest with
  a known-unsafe version bump; assert exit code 1 and the expected finding
  code/message appear in output. A second fixture with only safe changes
  asserts exit code 0.

## Package identity

- **Name:** `crdshift` (verified free under the `jay-tank` GitHub account at
  design time, alongside 9 other candidates).
- **Ecosystem:** Go module. Published via a tagged public GitHub repo —
  `pkg.go.dev` auto-indexes from there; there is no separate registry
  upload step the way PyPI/npm require (see
  `docs/package-push-and-publish.md`).
- **License:** MIT (matches the pattern used across the existing catalog
  and `disputeguard`).
- **Local path:** `packages/go/crdshift/`.

## Open items for the implementation plan

None — all decisions above were confirmed with Jay during brainstorming.
Next step is `writing-plans` to turn this into an implementation plan.
