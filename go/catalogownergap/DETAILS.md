# catalogownergap — Design Details

## Research pass (cheap, 2 searches — done honestly, not skipped)

Search 1: "backstage catalog-info.yaml pre-commit validator CI standalone"
Search 2: "static linter service catalog ownership metadata missing CLI"

Findings:

- **[RoadieHQ/backstage-entity-validator](https://github.com/RoadieHQ/backstage-entity-validator)**
  is a real, maintained standalone validator: a Node.js CLI
  (`npm install --global @roadiehq/backstage-entity-validator`,
  `validate-entity catalog/**/*.yaml`), also shipped as a GitHub Action and
  a Docker image, and used by [Roadie's own docs](https://roadie.io/docs/catalog/validator/)
  as the recommended pre-merge check. It runs Backstage's own
  `@backstage/catalog-model` schema/annotation validation *without* a live
  Backstage instance, which is the core standalone-validator gap this
  package's brief set out to check for.
- A Rust binary called `bsv` ("Backstage Schema Validator") was also
  referenced as a compiled, dependency-free CI-friendly validator.
- Backstage itself ships `backstage-cli repo lint`, runnable in CI against
  a repo's `catalog-info.yaml`, per community guidance.

**Honest conclusion: this space is not empty — it's not crowded either.**
Roadie's validator is schema/annotation-shaped: it confirms an entity is
*well-formed enough for Backstage to ingest* and checks known annotation
keys. What none of the tools found cover, by default, out of the box:

1. **A placeholder-owner heuristic.** Schema validators confirm
   `spec.owner` is present and syntactically a valid entity reference; none
   of them flag `owner: TODO` / `owner: unknown` / `owner:
   team-placeholder` as a de-facto orphaned service, because those are all
   syntactically valid strings.
2. **A lifecycle-convention check** (CO004) against the specific
   `experimental`/`production`/`deprecated` vocabulary Backstage documents
   as convention rather than schema-enforced.
3. **The CO005 "should be in the catalog but isn't" cross-directory
   heuristic** — every close tool found validates entities that already
   exist; none scan a repo tree for services that look deployable but have
   no `catalog-info.yaml` at all.

So `catalogownergap` is built and shipped, with this comparison disclosed
plainly rather than claiming an empty field. Its differentiation is (a) a
single dependency-free Go binary with no Node/npm/Docker requirement, and
(b) the three rules above, which the closest competitor does not apply.

## Architecture

1. **`parse.go`** — parses one or more YAML documents from a
   `catalog-info.yaml` file into an `Entity` struct, alongside a raw
   `map[string]interface{}` so `hasField` can distinguish "field absent"
   from "field present but empty" (needed for CO001's empty-owner check and
   CO002's missing-field check). Also detects the
   `# catalogownergap:ignore` suppression comment.
2. **`rules.go`** — CO001-CO004, each a pure function over one parsed
   `Entity`.
3. **`scan.go`** — walks a repo tree: finds every `catalog-info.yaml`/`.yml`
   file and runs the CO001-CO004 rules against each entity in it; separately
   walks the tree again for CO005, tracking which directories already have
   a catalog file in their ancestry, honoring `.catalogownergapignore` and
   always skipping `.git`/`node_modules`/`vendor`.
4. **`report.go`** — renders findings as text or JSON.
5. **`main.go`** — CLI entry point (`catalogownergap check <path> [--json]
   [--strict]`), exits 1 on any blocker (or, under `--strict`, any warning
   too).

## CO005: known false-positive risk (read before enabling `--strict` for it)

CO005 is the single most speculative rule in this package, and it is
intentionally kept a low-severity, low-confidence warning rather than a
blocker, for these reasons:

- **Test fixtures.** A `testdata/` or `fixtures/` directory that happens to
  contain both a `Dockerfile` (for an integration test's container) and a
  `go.mod`/`package.json` (for the module it belongs to) is not an
  independent service — it will still trip CO005.
- **Shared base-image directories.** A `docker/base/` directory with a
  `Dockerfile` used as a shared base image, sitting next to an unrelated
  `package.json` for a build tool, is not a deployable service.
- **Monorepo build tooling.** A root-level `package.json` used only for
  workspace tooling, combined with a top-level `Dockerfile` used only for a
  dev-environment image, can also trigger this heuristic without
  representing an actual undocumented service.

Given this, CO005 should be read as "worth a human glance," not "definitely
missing an owner" — `.catalogownergapignore` exists specifically to let a
repo silence known false positives once triaged.

## Testing

Pure-function unit tests for `parse.go`/`rules.go`/`scan.go`/`report.go`
using Go's standard `testing` package and `t.TempDir()`-based fixtures — no
network, no live Backstage instance. `main.go`'s `run()` is tested directly
(not via subprocess) plus against the checked-in `examples/` fixtures,
asserting both rendered output and exit codes.

## Explicitly out of scope for v0.1

- Validating against the full Backstage `catalog-model` JSON schema
  (annotation key correctness, entity-reference syntax, relation
  resolution) — `catalogownergap` checks the specific ownership/lifecycle
  gaps described above, not general schema conformance; pair it with
  Roadie's validator for that.
- Any live Backstage API calls or catalog import simulation.
- Group-vs-User ownership semantics (whether `spec.owner` should point at a
  `Group` rather than a `User` so the entity doesn't orphan when one person
  leaves) — a real, documented pitfall, deferred to a later version since it
  requires resolving the referenced entity kind, not just string presence.
