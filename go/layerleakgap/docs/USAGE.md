# Usage

```
layerleakgap scan <Dockerfile|directory> [--json] [--strict]
```

## Arguments

- `<Dockerfile|directory>` (required) — either:
  - a path to a single Dockerfile (any filename — an explicit path is
    always trusted, regardless of naming convention), or
  - a path to a directory. The directory itself is scanned
    (non-recursively) for files whose name matches common Dockerfile
    conventions (`Dockerfile`, `Dockerfile.<suffix>`, `Dockerfile-<suffix>`,
    `*.dockerfile`, case-insensitive), **and** its `.github/workflows/`
    subdirectory (if present) is scanned for `*.yml`/`*.yaml` files
    containing `docker build --build-arg` invocations. Either or both may
    be found; only a directory with neither produces a usage error.

Multi-stage Dockerfiles (multiple `FROM` instructions in one file) are
supported natively — `ARG`→`RUN` dataflow is tracked per build stage, so an
`ARG` declared in one stage is correctly not matched against a `RUN` in a
different stage.

## Flags

- `--json` — emit findings as a JSON array instead of human-readable text.
  Each element has `code`, `severity`, `message`, `key`, `file`, `line`. An
  empty result is `[]`.
- `--strict` — also exit non-zero when only warning-level findings
  (`LL003`/`LL004`) are present. Without `--strict`, warnings alone always
  exit 0 (informational).

## Ignoring findings

- **`.layerleakgapignore`** — placed next to the Dockerfile (or in the
  directory passed to `scan`). One entry per line:
  - a bare code, e.g. `LL003`, ignores every finding of that code
  - a `<file>:<line>` pair, e.g. `Dockerfile:12`, ignores any finding on
    that exact line
  - blank lines and lines starting with `#` are ignored
- **Inline comment** — add `# layerleakgap:ignore` anywhere on the flagged
  Dockerfile line itself. Applies only to that one line.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | No findings, or only warning-level findings without `--strict` |
| 1 | At least one `LL001`/`LL002`, or (with `--strict`) any warning |
| 2 | Usage error: missing/unknown flag, path not found, or neither a Dockerfile nor a GitHub Actions workflow found |

## CI examples

### GitHub Actions

```yaml
- name: layerleakgap
  run: |
    go install github.com/jay-tank/layerleakgap@latest
    layerleakgap scan .
```

### GitLab CI

```yaml
layerleakgap:
  stage: test
  script:
    - go install github.com/jay-tank/layerleakgap@latest
    - layerleakgap scan .
```

A non-zero exit from either fails the pipeline on any `LL001`/`LL002`
finding (or any finding at all with `--strict`).
