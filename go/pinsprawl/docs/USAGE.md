# Usage

## CLI

```sh
pinsprawl check <repo-dir> [--json]
```

- `<repo-dir>` — root of the repository (or subtree) to scan. `pinsprawl`
  walks it recursively, skipping `.git` and `.terraform` directories.
- `--json` — emit findings as a JSON array instead of human-readable text.

## Exit codes

| Code | Meaning |
| :--- | :--- |
| `0` | No blocker findings |
| `1` | At least one PS001 blocker finding |
| `2` | Usage error (bad args, missing/unreadable path) |

## Rules

| Rule | Severity | Trigger |
| :--- | :--- | :--- |
| PS001 | blocker | Same provider `source` pinned to different version constraint strings across modules |
| PS002 | warn | A `required_providers` entry has a `source` but no `version` constraint |
| PS003 | warn | Modules declare different `required_version` (Terraform/OpenTofu core) constraints |

## CI integration

### GitHub Actions

```yaml
- name: Install pinsprawl
  run: go install github.com/jay-tank/pinsprawl@latest

- name: Check provider version pinning
  run: pinsprawl check ./infra
```

`pinsprawl` exits `1` on any PS001 finding, failing the job. Warnings
(PS002/PS003) are printed but do not fail the build in v0.1.

### JSON output for tooling

```sh
pinsprawl check ./infra --json | jq '.[] | select(.severity == "blocker")'
```

## What it does not do (v0.1 scope)

- No semver range intersection — constraint strings are compared as exact
  text, so semantically-equivalent-but-differently-written constraints
  (e.g. `>= 5.0, < 6.0` vs `~> 5.0`) will be flagged even though they
  resolve to the same range. Standardize on one constraint style per
  provider to avoid false positives.
- No resolution of `module "x" { source = "../modules/x" }` module calls
  — a "module" is simply a directory containing `.tf` files, not a
  resolved Terraform module graph.
- No lockfile (`.terraform.lock.hcl`) inspection — only declared
  constraints in source, not resolved/locked versions.
