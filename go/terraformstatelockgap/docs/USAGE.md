# Usage

## CLI

```sh
terraformstatelockgap check <tf-dir> [--json]
```

- `<tf-dir>` — directory containing the `*.tf` files for one Terraform root
  module (not recursive — matching how a single root module's source files
  are laid out in one directory).
- `--json` — emit findings as a JSON array instead of human-readable text.

## Exit codes

| Code | Meaning |
| :--- | :--- |
| `0` | Clean — no backend block found, or every backend found has locking (TL002 warnings do not affect exit code) |
| `1` | At least one TL001 blocker finding |
| `2` | Usage error (bad arguments, directory not found, not a directory) |

Note: a Terraform config with **no** `backend` block at all (e.g. using the
default `local` backend implicitly, or not yet configured for remote state)
is treated as clean (exit `0`), not an error — not every Terraform config
declares a remote backend explicitly.

## Rules

| Rule | Severity | Backend | Trigger |
| :--- | :--- | :--- | :--- |
| TL001 | blocker | `s3` | No `dynamodb_table` attribute and no `use_lockfile = true` — no locking mechanism in effect at all |
| TL001 | blocker | `consul` | `lock = false` explicitly set — locking, which is on by default, has been turned off |
| TL002 | warn | `local` | Locking works (OS filesystem locks) but is inherently single-machine, unsuitable for team/CI use |

`gcs` and `azurerm` backends are **never** flagged: both provide locking
automatically with no separate configuration possible. See
[`DETAILS.md`](../DETAILS.md) for the full sourced rationale per backend
type.

## CI integration

### GitHub Actions

```yaml
- name: Install terraformstatelockgap
  run: go install github.com/jay-tank/terraformstatelockgap@latest

- name: Check Terraform backend state locking
  run: terraformstatelockgap check ./infra
```

A blocker finding (TL001) fails the step with exit code 1; a TL002 warning
(local backend) is printed but does not fail the build.
