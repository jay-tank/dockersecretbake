# witdrift — Design Details

## Why this exists

WASM's Component Model defines interfaces using WIT files. When a `.wit`
interface evolves, there is no dedicated tool that flags breaking changes —
removed functions, changed signatures, removed record fields — before a
component's interface version is bumped. Verified via research at design
time: no dedicated WIT breaking-change/diff/compat tool exists (checked
GitHub, crates.io, Bytecode Alliance's own repos, wasmCloud, Spin/Fermyon).
`wit-parser`'s `Resolve` type has semver-based *merging* for combining
compatible interface versions at build time, but this silently *assumes*
compatibility rather than *verifying* it — a meaningfully different thing.

This is the Component Model's analog to the reference utility catalog's
`depnotice` (OpenAPI spec-diff, Go) — but a genuinely distinct problem:
different file format (WIT vs JSON/YAML schema), different ecosystem, and a
different breaking-change taxonomy driven by WIT's own structural subtyping
rules rather than REST/OpenAPI semantics.

## Architecture — pipeline order

1. **`parse.rs`** — wraps `wit-parser::Resolve` to load a single
   self-contained `.wit` file into a queryable interface graph
   (`Resolve::default()` + `Resolve::push_str`).
2. **`diff.rs`** — walks two resolved `Resolve` graphs, comparing named
   interfaces' functions (by name) and record types (by name, field set),
   producing a flat, domain-agnostic list of `Change`s: function-removed,
   signature-changed, field-removed. Function signatures are compared via a
   canonical string rendering (`type_str`) rather than raw `Type`/`TypeId`
   equality, because the old and new files parse into two entirely separate
   `Resolve` graphs with unrelated `TypeId` numbering — `TypeId`s from one
   graph are meaningless in the other.
3. **`rules.rs`** — maps each `Change` to a `Finding` (WD001/WD002/WD003, all
   blockers) with a human-readable message. This is where the actual
   WIT-specific differentiator lives, not in the diffing mechanism itself.
4. **`report.rs`** — orchestrates parsing both files, diffing, applying
   rules, and rendering text/JSON output.
5. **`main.rs`** — thin CLI entry point (`witdrift diff <old.wit> <new.wit>
   [--json]`), exits 1 on any blocker finding — matching the exit-code
   convention already used by `crdshift`.
6. **`lib.rs`** — re-exports the pipeline as `witdrift::run(old, new)` so
   both the binary and the integration tests share one entry point.

## Parsing approach

v0.1 uses the real `wit-parser` crate (`0.257.1`, Bytecode Alliance) and its
`Resolve` API — not a hand-rolled parser. `Resolve::push_str` on a single
`.wit` file with its own `package` declaration parses cleanly without
needing multi-file package resolution, which keeps v0.1 within `wit-parser`'s
straightforward path while still using its real semantic model (`Function`,
`Record`, `Field`, `Type`/`TypeDefKind`) rather than approximating WIT syntax
by hand.

## Differentiator vs. a generic WIT tool

`wit-parser`'s own tooling is about *building* — resolving and merging WIT
packages so bindings generators can consume them, which requires *assuming*
version compatibility to do its job. `witdrift` is the missing verification
step: it treats two `.wit` files as an explicit old/new pair and reports
exactly what changed in terms an interface consumer cares about — is my
existing call to this function still going to link, is this field still
going to be there.

## Testing

Fixture-based: `testdata/` holds pairs of `.wit` files exercising each rule
— a clean pair (no breaking changes, an addition only), a breaking pair per
rule (WD001, WD002, WD003), plus a combined fixture pair exercising all
three at once (mirroring `crdshift`'s `unsafe.yaml` pattern). Integration
tests in `tests/integration_test.rs` call `witdrift::run` directly against
each fixture pair and assert on the resulting `Finding` codes — no
subprocess, no network, no live component execution.

## Explicitly out of scope for v0.1

- Full WIT structural-subtyping-aware breaking-change detection (e.g.
  variant/enum case addition being breaking only for imports, not exports;
  resource method changes; interface/world-level semver-bump validation).
  Real, valuable, and exactly what a v0.2 should add.
- Multi-file WIT package resolution (`use` across separate files/deps) —
  v0.1 targets single self-contained interface files.
- Any live component instantiation/execution — this is a pure static
  `.wit`-file diff tool, no runtime involvement.
- Any non-WIT interface format.
