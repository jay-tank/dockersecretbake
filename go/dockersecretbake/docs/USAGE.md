# Usage

```
dockersecretbake scan <Dockerfile|directory> [--json] [--strict]
```

## Arguments

- `<Dockerfile|directory>` (required) — either:
  - a path to a single Dockerfile (any filename — an explicit path is
    always trusted, regardless of naming convention), or
  - a path to a directory, which is scanned (non-recursively) for files
    whose name matches common Dockerfile conventions: `Dockerfile`,
    `Dockerfile.<suffix>`, `Dockerfile-<suffix>`, or `*.dockerfile`
    (case-insensitive). All matching files are parsed and their findings
    combined into one report.

Multi-stage Dockerfiles (multiple `FROM` instructions in one file) are
supported natively — every `ENV`/`ARG` instruction in every stage is
checked, regardless of which stage it's in.

## Flags

- `--json` — emit findings as a JSON array instead of human-readable text.
  Each element has `code`, `severity`, `message`, `key`, `file`, `line`.
  An empty result is `[]`.
- `--strict` — also exit non-zero when only `DB002` (warning-level)
  findings are present. Without `--strict`, `DB002` alone always exits 0
  (informational).

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | No findings, or only `DB002` findings without `--strict` |
| 1 | At least one `DB001` finding, or (with `--strict`) at least one `DB002` |
| 2 | Usage error: missing/unknown flag, path not found, path is neither a valid file nor a directory with a Dockerfile in it, or a Dockerfile could not be read |

## CI examples

### GitHub Actions

```yaml
- name: Check Dockerfiles for baked secrets
  run: |
    go install github.com/jay-tank/dockersecretbake@latest
    dockersecretbake scan . --strict
```

### Pre-commit-style local check

```bash
dockersecretbake scan ./Dockerfile || {
  echo "Fix the findings above before committing this Dockerfile." >&2
  exit 1
}
```

## What counts as a finding

See [`DETAILS.md`](../DETAILS.md) for the full rule definitions, the exact
value heuristic (what counts as "secret-shaped" vs. a placeholder or a
build-time reference), and its documented false-positive/false-negative
limits.
