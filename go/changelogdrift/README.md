# changelogdrift

A static CLI that flags a version bump in a package manifest with no
corresponding entry for that version in `CHANGELOG.md`.

It's a common real slip: a release PR bumps the version field in
`package.json`, `pyproject.toml`, or `Cargo.toml`, but the author forgets to
add the changelog entry (or adds it under the wrong heading). Downstream
consumers then have no record of what changed in that release.

`changelogdrift` cross-references the manifest's version field against
`CHANGELOG.md` directly, as a single static binary. No CI wiring, no
GitHub-specific Action inputs, and it works the same on your laptop as in CI.

## Install

```sh
go install github.com/jay-tank/changelogdrift@latest
```

Or build from source:

```sh
git clone https://github.com/jay-tank/changelogdrift
cd changelogdrift
CGO_ENABLED=0 go build -o changelogdrift .
```

## Usage

```sh
changelogdrift check <dir> [--json] [--strict]
```

```sh
$ changelogdrift check ./examples/npm-example
Found 1 changelog drift finding(s):

  [CD001] (blocker) package.json: package.json declares version 1.3.0 but CHANGELOG.md has no matching heading
```

Exit codes:

- `0` — clean, or no `CHANGELOG.md` file at all (not this tool's business to
  force a project to keep one).
- `1` — a `CD001` blocker finding was reported (or a warning was reported and
  `--strict` was passed).
- `2` — usage error (no supported manifest found, bad directory, bad flags).

See [docs/USAGE.md](docs/USAGE.md) for the full CLI reference and
[DETAILS.md](DETAILS.md) for exactly how versions and changelog headings are
parsed, including documented limitations.

## Supported ecosystems

| Ecosystem | Manifest file    | Version location                                          |
| --------- | ---------------- | ---------------------------------------------------------- |
| npm       | `package.json`   | top-level `"version"` field                                 |
| Python    | `pyproject.toml` | `[project]` (PEP 621) or `[tool.poetry]` `version` field     |
| Rust      | `Cargo.toml`     | `[package]` `version` field                                  |

Go modules are intentionally out of scope: `go.mod` has no version field to
cross-check against.

## Why this exists

Per-ecosystem "changelog enforcer" GitHub Actions exist (for example
[dangoslen/changelog-enforcer](https://github.com/dangoslen/changelog-enforcer)),
but they check whether `CHANGELOG.md` was modified in a pull request diff via
the GitHub API — they don't parse a manifest's version field themselves, and
they only run inside CI on a PR. `changelogdrift` is a standalone static
binary that reads the manifest and the changelog directly and cross-checks
them, so it runs locally before you even open a PR, and it works the same way
across three ecosystems instead of needing separate per-language tooling.

## License

MIT, see [LICENSE](LICENSE).
