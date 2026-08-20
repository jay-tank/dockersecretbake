# witdrift — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay (autonomous finalization per Jay's explicit request), pending implementation plan

## Problem

WASM's Component Model defines interfaces using WIT (WebAssembly Interface
Types) files. When a `.wit` interface evolves, there is no dedicated tool
that flags breaking changes — removed functions, changed signatures,
removed record fields — before a component's interface version is bumped.
Verified via research: no dedicated WIT breaking-change/diff/compat tool
exists (checked GitHub, crates.io, Bytecode Alliance's own repos, wasmCloud,
Spin/Fermyon). `wit-parser`'s `Resolve` type has semver-based *merging* for
combining compatible interface versions at build time, but this silently
*assumes* compatibility rather than *verifying* it — a meaningfully
different thing. This is the Component Model's analog to the reference
utility catalog's `depnotice` (OpenAPI spec-diff, Go) — but a genuinely
distinct problem: different file format (WIT vs JSON/YAML schema),
different ecosystem, and a different breaking-change taxonomy driven by
WIT's own structural subtyping rules rather than REST/OpenAPI semantics.

## Goal

Ship `witdrift` v0.1, a Rust CLI that diffs two versions of a WIT interface
definition and flags breaking changes as CI-gating blockers, using the
official `wit-parser` crate (Bytecode Alliance) for parsing.

## Scope (v0.1)

**In scope — three deterministic checks, kept tight given the real
complexity of WIT's full subtyping semantics:**
- **WD001** (blocker): a function present in the old interface is absent in
  the new one (removed function).
- **WD002** (blocker): a function present in both versions has a changed
  parameter list (count, order, or type) or a changed return type.
- **WD003** (blocker): a record type present in both versions has a field
  removed.

**Explicitly out of scope for v0.1** (deferred, not silently missing):
- Full WIT structural-subtyping-aware breaking-change detection (e.g.
  variant/enum case addition being breaking only for imports, not exports;
  resource method changes; interface/world-level semver-bump validation).
  This is real, valuable, and exactly what a v0.2 should add — but it's a
  significantly larger scope than a first release should attempt.
- Any live component instantiation/execution — this is a pure static
  `.wit`-file diff tool, no runtime involvement.
- Any non-WIT interface format.

## Input

Two `.wit` file paths (or a WIT package directory), parsed via the
`wit-parser` crate's `Resolve` API. `witdrift diff <old.wit> <new.wit>`.

## Architecture

- **`parse.rs`** — wraps `wit-parser::Resolve` to load a `.wit` file/package
  into a queryable interface graph.
- **`diff.rs`** — walks two resolved interface graphs, comparing functions
  (by name, within each named interface) and record types (by name, field
  set), producing a flat list of raw `Change` values (function-removed,
  signature-changed, field-removed).
- **`rules.rs`** — maps each `Change` to a `Finding` (WD001/WD002/WD003, all
  blockers) with a human-readable message.
- **`report.rs`** — orchestrates parsing both files, diffing, applying
  rules, and rendering text/JSON output.
- **`main.rs`** — CLI entry point (`witdrift diff <old.wit> <new.wit>
  [--json]`), exits 1 on any blocker finding — matching the exit-code
  convention already used by `crdshift`.

## Testing

Fixture-based: `testdata/` holds pairs of `.wit` files exercising each rule
— a clean pair (no breaking changes) and a breaking pair per rule (WD001,
WD002, WD003), plus a combined fixture pair exercising all three at once
(mirroring `crdshift`'s `unsafe.yaml` pattern). Pure unit tests against
`wit-parser`'s parsed output — no network, no live component execution.

## Package identity

- **Name:** `witdrift` (verified free on crates.io and under `jay-tank` on
  GitHub at design time, alongside `witvet`/`witguard`).
- **Ecosystem:** Rust / crates.io. Published via a tagged public GitHub repo
  plus a `cargo publish` step (crates.io, unlike Go modules, does require an
  explicit publish step — see the push/publish process doc for the general
  pattern; a Rust-specific publish addendum will be added when this package
  is ready to publish).
- **License:** MIT.
- **Local path:** `packages/rust/witdrift/`.

## Open items for the implementation plan

None — scope finalized directly per Jay's explicit request to proceed
without further clarifying questions. Next step is `writing-plans`.
