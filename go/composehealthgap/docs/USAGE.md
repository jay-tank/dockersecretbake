# Usage

## CLI

```sh
composehealthgap check <compose-file-or-dir> [--json] [--strict]
```

`<compose-file-or-dir>` is either a direct path to a Compose file, or a
directory — in which case composehealthgap looks for, in order:
`docker-compose.yml`, `docker-compose.yaml`, `compose.yml`, `compose.yaml`.

```sh
composehealthgap check docker-compose.yml
composehealthgap check .
composehealthgap check compose.yaml --json
composehealthgap check compose.yaml --strict
```

## Exit codes

| Code | Meaning                                                        |
|------|-----------------------------------------------------------------|
| 0    | No findings, or CH002 warnings only (without `--strict`)        |
| 1    | At least one CH001 blocker finding, or any finding with `--strict` |
| 2    | Usage error, unreadable file, no compose file found, invalid YAML, or missing `services:` key |

## CI wiring (GitHub Actions)

```yaml
- name: Check depends_on / healthcheck coverage
  run: |
    go install github.com/jay-tank/composehealthgap@latest
    composehealthgap check docker-compose.yml
```

Add `--strict` if the team wants CH002 (missing healthcheck on a
backing-service-shaped dependency) to also fail the build; otherwise it
prints but doesn't block, so surface it in review by archiving `--json`
output as a build artifact.

## Interpreting findings

- **CH001** — change the dependent's `depends_on` entry to long-form with
  `condition: service_healthy`:

  ```yaml
  depends_on:
    db:
      condition: service_healthy
  ```

  If the dependent genuinely doesn't need to wait for the dependency to be
  healthy, consider whether the dependency's `healthcheck` should exist at
  all — an unused healthcheck is a maintenance smell even where it isn't
  actively wrong.

- **CH002** — either add a `healthcheck` to the dependency (if it's the kind
  of service that has a meaningful readiness signal beyond "process started",
  which is true of essentially every database/broker/search-engine image),
  or, if the dependency really does start near-instantly and a healthcheck
  would add nothing, no action is needed — this is a warning precisely
  because composehealthgap can't tell those two cases apart from the file
  alone.

## Known limitations

- **Single file, no overlay merging.** composehealthgap does not resolve
  `docker-compose.override.yml` or Compose's `include:` directive. Point it
  at the fully-rendered file if your project splits config across multiple
  files (e.g. via `docker compose config > rendered.yaml` first).
- **`depends_on` targets outside the given file are skipped, not flagged.**
  If service `a` depends on service `b` and `b` isn't defined in the file
  composehealthgap was given, that dependency is silently skipped rather than
  treated as a finding — composehealthgap has no information about `b` at
  all in that case.
- **CH002's backing-service detection is image-name substring matching**,
  not semantic understanding of what an image runs. See
  [DETAILS.md](../DETAILS.md) for the exact pattern list and its limits —
  in short, it can both under- and over-match on unusually-named images.
- **`healthcheck: { disable: true }`** is treated as "no active healthcheck,"
  matching Compose's own runtime behavior — see DETAILS.md for the reasoning.
