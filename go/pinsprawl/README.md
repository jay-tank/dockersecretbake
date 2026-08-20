# pinsprawl

Detects Terraform/OpenTofu **provider version-pin sprawl** across a
multi-module repository: the same provider pinned to different, conflicting
version constraints in different modules — a silent source of `terraform
init` surprises, mismatched lockfiles, and "works on my module" drift.

Zero-config, deterministic, no network access, no external dependencies.

## Install

```sh
go install github.com/jay-tank/pinsprawl@latest
```

Or build from source:

```sh
git clone https://github.com/jay-tank/pinsprawl.git
cd pinsprawl
go build -o pinsprawl .
```

## Usage

```sh
pinsprawl check <repo-dir> [--json]
```

Walks `<repo-dir>` recursively, parses every `*.tf` file's `terraform {
required_providers { ... } }` block, and reports:

- **PS001** (blocker) — the same provider `source` is pinned to different
  version constraint strings across modules.
- **PS002** (warn) — a `required_providers` entry declares a `source` but no
  `version` constraint at all (fully floating).
- **PS003** (warn) — modules declare different `required_version`
  constraints for Terraform/OpenTofu itself.

### Exit codes

| Code | Meaning |
| :--- | :--- |
| `0` | No blocker findings (warnings may still be printed) |
| `1` | At least one blocker finding (PS001) |
| `2` | Usage error / bad input (missing dir, unreadable file, etc.) |

### Example

```sh
$ pinsprawl check ./infra
[BLOCK] PS001: provider hashicorp/aws has conflicting version constraints across modules: "~> 4.0" in [modules/network]; "~> 5.0" in [modules/compute]
[WARN ] PS003: terraform required_version differs across modules: ">= 1.5.0" in [modules/compute]; ">= 1.6.0" in [modules/network]

1 blocker(s), 1 warning(s)
$ echo $?
1
```

See [docs/USAGE.md](docs/USAGE.md) for CI integration and
[DETAILS.md](DETAILS.md) for the rationale and how it compares to other
Terraform tooling.

## License

MIT — see [LICENSE](LICENSE).
