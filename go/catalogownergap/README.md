# catalogownergap

[![CI](https://github.com/jay-tank/catalogownergap/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/catalogownergap/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/jay-tank/catalogownergap.svg)](https://pkg.go.dev/github.com/jay-tank/catalogownergap)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A zero-config CLI that statically validates Backstage `catalog-info.yaml`
files across a repo or monorepo — **before** they ever reach a live
Backstage instance — flagging orphaned services with no accountable owner,
malformed entities Backstage will silently mis-ingest, and (as a low-
confidence heuristic) services that look deployable but aren't in the
catalog at all.

Backstage's own `catalog-model` validation only runs at ingestion time
inside a live Backstage instance, and its errors are typically visible only
to platform-team admins — not the developer opening the PR. Standalone
pre-merge validators do exist (notably [RoadieHQ's
backstage-entity-validator](https://github.com/RoadieHQ/backstage-entity-validator),
Node/Docker-based), so this is not an unclaimed space — see
[DETAILS.md](DETAILS.md) for the honest comparison. `catalogownergap`'s
angle is a zero-install, dependency-free single Go binary plus a specific
set of ownership/lifecycle rules (including the placeholder-owner and
orphan-service heuristics) that the closest existing tool doesn't apply by
default.

## Quick start

```bash
go install github.com/jay-tank/catalogownergap@latest
catalogownergap check ./my-repo
```

```
Found 1 issue(s): 1 blocker(s), 0 warning(s)

  [CO001] (blocker) services/checkout/catalog-info.yaml: spec.owner is missing or a placeholder value ("TODO") — this entity has no accountable owner
```

Exit code `1` on any blocker — wire it into CI as a pre-merge gate.

## v0.1 scope

- **CO001** (blocker) — `spec.owner` missing, empty, or a placeholder
  (`TODO`, `unknown`, `team-placeholder`).
- **CO002** (blocker) — missing required top-level field: `apiVersion`,
  `kind`, or `metadata.name`.
- **CO003** (warn) — a `Component` with no `spec.type`.
- **CO004** (warn) — a `Component` with `spec.lifecycle` missing or not one
  of `experimental`/`production`/`deprecated`.
- **CO005** (warn, low-confidence heuristic) — a directory with both a
  `Dockerfile` and a package manifest (`package.json`/`go.mod`/
  `pyproject.toml`/`pom.xml`) but no `catalog-info.yaml` anywhere in its
  ancestry. See [DETAILS.md](DETAILS.md) for this rule's known
  false-positive risk.
- Ignore a file via a `# catalogownergap:ignore` YAML comment, or a
  directory via `.catalogownergapignore` at repo root.
- `--strict` escalates warnings to exit code 1; `--json` for machine output.

See [DETAILS.md](DETAILS.md) for the full design and research, and
[docs/USAGE.md](docs/USAGE.md) for the complete CLI/exit-code reference.

## License

MIT
