# catalogownergap — Usage Reference

## Installation

```bash
go install github.com/jay-tank/catalogownergap@latest
```

Or download a prebuilt binary from the GitHub Releases page once available.

## CLI

```bash
catalogownergap check <path> [--json] [--strict]
```

- `<path>` — a directory to walk recursively (or a single
  `catalog-info.yaml` file's directory). Every `catalog-info.yaml` /
  `catalog-info.yml` found is validated.
- `--json` — emit findings as a JSON array instead of human-readable text.
- `--strict` — also exit `1` when only warnings (no blockers) were found.

## Exit codes

- `0` — no blockers found (and, without `--strict`, any warnings present
  don't change this).
- `1` — at least one blocker finding (CO001/CO002), or, under `--strict`,
  at least one warning finding (CO003/CO004/CO005).
- `2` — usage error (bad arguments, path not found, unreadable file).

## Detection rules (v0.1)

| Code | Severity | Rule | Why it matters |
|---|---|---|---|
| CO001 | blocker | `spec.owner` missing, empty, or a placeholder (`TODO`, `unknown`, `team-placeholder`, case-insensitive) | An orphaned service with no accountable owner is a classic IDP failure mode — nobody knows who to page. |
| CO002 | blocker | Missing `apiVersion`, `kind`, or `metadata.name` | Backstage will silently fail to ingest, or mis-ingest, a malformed entity. |
| CO003 | warn | `kind: Component` with no `spec.type` | Backstage catalog UIs group/filter by type; an untyped Component is effectively unclassified. |
| CO004 | warn | `kind: Component` with `spec.lifecycle` missing or not `experimental`/`production`/`deprecated` | Lifecycle drives catalog-wide expectations (support level, deprecation warnings); a non-standard value breaks that convention silently. |
| CO005 | warn (low-confidence heuristic) | A directory has a `Dockerfile` + package manifest (`package.json`/`go.mod`/`pyproject.toml`/`pom.xml`) but no `catalog-info.yaml` in it or any parent up to repo root | Heuristic for "this looks like a service that should be in the catalog but isn't." Has real false-positive risk — see DETAILS.md. |

## Ignoring known false positives

- **Per-file:** add a `# catalogownergap:ignore` comment anywhere in a
  `catalog-info.yaml` to suppress all findings for every entity it defines.
- **Per-directory:** add a `.catalogownergapignore` file at repo root, one
  directory path (relative to root) per line, `#`-comments and blank lines
  ignored. Matching directories are skipped entirely (both for
  CO001-CO004 file discovery and for the CO005 heuristic).
- `.git`, `node_modules`, and `vendor` directories are always skipped.

## What v0.1 does NOT check (by design)

- Full Backstage `catalog-model` JSON-schema conformance (annotation key
  correctness, entity-reference syntax/resolution) — see a dedicated
  schema validator (e.g. RoadieHQ's `backstage-entity-validator`) for that.
- Whether `spec.owner` resolves to a `Group` vs. a `User` entity.
- Any live Backstage catalog API interaction.
