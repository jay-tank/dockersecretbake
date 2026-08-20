# serdedrift — Design Details

## Why this exists

`#[derive(Serialize, Deserialize)]` structs and enums define a wire
format by convention, not by a checked contract. Rust's compiler
guarantees the Rust-level type still compiles after a field rename or
removal; it says nothing about whether data serialized by an *older*
build of the same type can still be deserialized by the new one. serde's
own documentation recommends `#[serde(rename = "...")]` paired with
`#[serde(alias = "<old name>")]` for exactly this reason, but nothing
enforces that the alias was actually added at the moment a field's wire
name changes — it is a manual, easy-to-forget discipline, not a checked
one. This is a real, repeatedly-documented footgun (serde issue tracker,
numerous blog postmortems) for anything that persists serialized state
across deploys or exchanges messages across service versions during a
rolling upgrade.

Verified via research at design time:
- `cargo-semver-checks` checks *Rust API* semver (public function
  signatures, trait impls, struct field visibility) — it has no concept
  of serde's *wire* representation (`rename`/`alias`/`rename_all`) at
  all; a field rename with `#[serde(rename)]` doesn't even change the
  Rust-visible field name, so it is invisible to API-semver tooling by
  construction.
- clippy has no lint in this space — `clippy::` lints operate on a single
  compilation, not a diff between two versions of a type, so there is
  nothing to "already cover" here (unlike e.g. `undocumented_unsafe_blocks`,
  which is a single-version lint and was ruled out as already-solved for a
  different package idea in this same research pass).
- serde itself has no `--check-compat` or lint mode; the crate authors'
  own recommendation for this exact scenario is "add `#[serde(alias)]`
  and don't forget it," which is the manual, tedious, currently-unautomated
  work this tool targets.
- No dedicated open-source tool does two-version serde wire-format
  breaking-change diffing today (checked GitHub, crates.io, serde's own
  repo/FAQ, cargo-semver-checks' issue tracker for feature requests in
  this space).

This is the serde/Rust analog to the reference utility catalog's
`depnotice` (OpenAPI spec-diff, Go) and to `witdrift` (WIT interface
breaking-change diff, Rust) in this same package set — but a genuinely
distinct problem in each case: different source format (Rust struct/enum
source vs. WIT vs. OpenAPI JSON/YAML), different ecosystem, and a
different breaking-change taxonomy driven specifically by serde's
rename/alias/rename_all/default/skip semantics rather than WIT structural
subtyping or REST/OpenAPI schema semantics.

## Architecture — pipeline order

1. **`parse.rs`** — parses a single Rust source file with the real `syn`
   crate (`syn::parse_str::<syn::File>`) and walks top-level `struct`/
   `enum` items. For each item carrying `#[derive(Serialize)]` and/or
   `#[derive(Deserialize)]` (detected by string-matching the derive
   list's tokens — good enough for v0.1's single-file scope, since we
   don't resolve macro re-exports), it extracts a [`WireContainer`]
   (`src/model.rs`): the container's `#[serde(rename_all)]` style and,
   per field/variant, its Rust identifier, the ordered list of wire
   names it accepts (primary name first, then `alias`es), whether it's
   defaultable (`#[serde(default)]` or `Option<_>`), and whether it's
   skipped (`#[serde(skip)]`/`#[serde(skip_deserializing)]`).
2. **`rename.rs`** — a minimal reimplementation of serde's `rename_all`
   case-conversion table (`camelCase`, `PascalCase`, `snake_case`,
   `SCREAMING_SNAKE_CASE`, `kebab-case`, `SCREAMING-KEBAB-CASE`,
   `lowercase`, `UPPERCASE`), used to compute a field's *implicit* wire
   name when there's no explicit `#[serde(rename)]`.
3. **`rules.rs`** — `diff_containers` compares an old and new
   `WireContainer` of the same name field-by-field (matched by Rust
   identifier, since a rename keeps the identifier but changes the wire
   name) and emits SD001/SD002/SD003 findings. This is where the
   serde-specific differentiator lives, not in the parsing mechanism
   itself.
4. **`lib.rs`** — `diff_sources(old_src, new_src)` orchestrates parsing
   both files and diffing every container that appears (by name) in
   both, sorting findings for deterministic output. Only containers with
   `Deserialize` are considered, since the risk is exclusively about
   *reading* old data — a `Serialize`-only type changing shape has no
   backward-compatibility hazard for existing stored data.
5. **`main.rs`** — thin CLI entry point (`serdedrift diff <old.rs>
   <new.rs>`), exits 1 on any finding.

## Parsing approach

v0.1 uses the real `syn` crate (`3.0.3`) with its `full` + `extra-traits`
features, and `Attribute::parse_nested_meta` (syn's official API for
walking `#[attr(key = "value", flag, ...)]` meta lists) to read
`#[serde(...)]` attributes — not a hand-rolled attribute-string parser.
Container- and field-level attributes are extracted through the same
helper (`parse_nested_meta`), matching serde_derive's own attribute
grammar for the subset serdedrift understands (`rename`, `alias`,
`rename_all`, `default`, `skip`, `skip_deserializing`, `untagged`).
Unrecognized `key = value` pairs inside `#[serde(...)]` are consumed and
ignored rather than causing a parse error, so serdedrift doesn't break on
attributes it doesn't yet model (e.g. `#[serde(with = "...")]`).

## Differentiator vs. existing tooling

`cargo-semver-checks` and clippy both operate on a single Rust
compilation's API surface; neither has (or could easily have, without a
wire-format model) any notion of "the *serialized bytes* an older binary
produced." `serdedrift` is the missing verification step: given an old
and new version of the same source file, it answers the question a
service maintainer actually has — will data written by yesterday's
binary still deserialize correctly under today's?

## Testing

Fixture-based: `testdata/` holds pairs of `.rs` files exercising each
rule — a clean pair (an added optional field plus an unrelated
container, no breaking changes), a breaking pair per rule (SD001, SD002,
SD003), and a "renamed with alias kept" pair proving a *correct* rename
is not flagged. Integration tests in `tests/integration_test.rs` call
`serdedrift::diff_sources` directly against each fixture pair and assert
on the resulting finding codes — no subprocess, no network.

## Explicitly out of scope for v0.1

- Enum tagging-representation changes (`#[serde(tag = "...")]` internal
  vs. external vs. adjacent vs. untagged) beyond field/variant-name
  tracking — v0.1 diffs variant name/field sets uniformly regardless of
  tagging style. Real, and exactly what a v0.2 should add.
- `#[serde(flatten)]` — a flattened field's wire names come from its
  *inner* type's fields, which v0.1 does not resolve across types.
- Cross-file/cross-crate type resolution — v0.1 diffs two single source
  files passed directly on the command line, matching containers by
  name within each file.
- Any non-serde serialization framework (bincode-only structs with no
  serde derive, protobuf, etc.).
