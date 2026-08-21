# Usage

## Command

```sh
changelogdrift check <dir> [--json] [--strict]
```

| Argument   | Description                                                                 |
| ---------- | ---------------------------------------------------------------------------- |
| `<dir>`    | Directory containing the manifest file(s) and `CHANGELOG.md` to check.       |
| `--json`   | Emit findings as an indented JSON array instead of human-readable text.      |
| `--strict` | Also fail (exit 1) when only warning-level (`CD002`) findings are present.   |

`check` scans `<dir>` for `package.json`, `pyproject.toml`, and `Cargo.toml`
(any or all that are present and contain a version field), then compares
each against `<dir>/CHANGELOG.md`.

## Exit codes

| Code | Meaning                                                                        |
| ---- | ------------------------------------------------------------------------------- |
| `0`  | No drift found, or `CHANGELOG.md` doesn't exist (nothing to check).             |
| `1`  | At least one `CD001` blocker (or a `CD002` warning with `--strict`).            |
| `2`  | Usage error: no supported manifest found, bad directory, bad flag, unparsable manifest. |

## Findings reference

| Code    | Severity | Meaning                                                                                          |
| ------- | -------- | -------------------------------------------------------------------------------------------------- |
| `CD001` | blocker  | The manifest's current version has no matching heading anywhere in `CHANGELOG.md`.                 |
| `CD002` | warning  | `CHANGELOG.md` has no Unreleased section and its top-most entry's version doesn't match the manifest. |

See [../DETAILS.md](../DETAILS.md) for the exact parsing rules and documented
limitations.

## Examples

Clean project (version matches a changelog heading):

```sh
$ changelogdrift check ./examples/python-example
No changelog drift found.
$ echo $?
0
```

Drifted project (version bumped, changelog not updated):

```sh
$ changelogdrift check ./examples/npm-example
Found 1 changelog drift finding(s):

  [CD001] (blocker) package.json: package.json declares version 1.3.0 but CHANGELOG.md has no matching heading
$ echo $?
1
```

JSON output, for scripting or CI:

```sh
$ changelogdrift check ./examples/rust-example --json
[
  {
    "code": "CD001",
    "severity": "blocker",
    "ecosystem": "rust",
    "manifest": "Cargo.toml",
    "version": "2.1.0",
    "message": "Cargo.toml declares version 2.1.0 but CHANGELOG.md has no matching heading"
  },
  {
    "code": "CD002",
    "severity": "warning",
    "ecosystem": "rust",
    "manifest": "Cargo.toml",
    "version": "2.1.0",
    "message": "CHANGELOG.md has no Unreleased section and its top-most entry (2.0.0) doesn't match Cargo.toml's version (2.1.0); the changelog may be behind"
  }
]
$ echo $?
1
```

No `CHANGELOG.md` present at all (not an error — some projects legitimately
don't keep one):

```sh
$ changelogdrift check ./some-project-without-a-changelog
No CHANGELOG.md found; nothing to check (this is not an error).
$ echo $?
0
```

## Using it locally, pre-commit, or in any CI system

Because `changelogdrift` is a plain static binary with no GitHub-specific
inputs, it runs the same way everywhere:

```sh
# Local, before opening a PR
changelogdrift check .

# In a pre-commit hook
changelogdrift check . || exit 1

# In any CI system (GitHub Actions, GitLab CI, CircleCI, ...)
- run: changelogdrift check . --strict
```
