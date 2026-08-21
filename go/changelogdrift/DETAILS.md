# DETAILS

Exact parsing rules, findings, and honest limitations of `changelogdrift` v0.1.

## Gap analysis (what already exists, and what's genuinely different here)

Before building this, I searched for existing tools that cross-reference a
package manifest's version field against `CHANGELOG.md` across multiple
ecosystems, in a single static tool.

What already exists:

- **[dangoslen/changelog-enforcer](https://github.com/dangoslen/changelog-enforcer)**
  — a real, actively maintained GitHub Action. It enforces that a changelog
  file was added/modified in a pull request diff (via the GitHub API), and
  can optionally check that a *given* version string (passed in as an
  action input, or extracted by a separate step) appears in the changelog.
  It does **not** parse `package.json`/`pyproject.toml`/`Cargo.toml` itself
  to discover the current version — that's left to the caller to wire up —
  and it only runs inside a GitHub Actions PR context (it needs a diff or
  the GitHub API), not as a standalone local check.
- **[Package.json version bump enforcer](https://github.com/marketplace/actions/package-json-version-bump-enforcer)**
  — checks that `package.json`'s version was bumped between commits. npm-only,
  says nothing about the changelog.
- **conventional-changelog-cli / changesets** — these *generate* changelogs
  from commit history or changeset files; they don't detect drift between an
  already-authored changelog and an already-bumped manifest.
- **ChangelogVersionTool (cvbump)** — bumps the version and writes the
  changelog entry together, for `package.json` and `pyproject.toml`. It's a
  writer/bumper workflow tool, not a drift *detector*, and doesn't cover
  Rust.

Genuine differentiation confirmed: no tool found parses the version field out
of `package.json`, `pyproject.toml`, and `Cargo.toml` itself and
cross-references it against `CHANGELOG.md` headings, as a single
dependency-free static binary that runs the same locally (pre-commit, in a
terminal) as it would in any CI system, without requiring a GitHub Actions
context, a git diff, or per-ecosystem wiring.

## Manifest version parsing

- **`package.json`**: standard `encoding/json` decode of the top-level
  `"version"` string field. Any other structure (workspaces, no version
  field) is silently skipped — a manifest without a `version` field is not
  treated as an error, just as "nothing to check" for that file.
- **`pyproject.toml`** and **`Cargo.toml`**: `changelogdrift` does **not**
  use a full TOML parser. It uses a line-oriented scan: find the named
  top-level table header (`[project]`, `[tool.poetry]`, or `[package]`) via
  the regex `^\s*\[([^\]]+)\]\s*$`, then look for a `version = "..."` line
  (single or double quotes) via `^\s*version\s*=\s*["']([^"']+)["']\s*$`
  within that table's body, up to the next table header or end of file.
  - For `pyproject.toml`, `[project]` (PEP 621) is checked first; if absent,
    `[tool.poetry]` is checked. If both are present, `[project]`'s version
    wins.
  - This is intentionally pragmatic rather than a full parser: it keeps the
    binary dependency-free and handles the overwhelming majority of
    real-world manifests. **Documented limitation**: a `version` key inside
    a nested inline table or an array-of-tables entry that shares the same
    top-level name (e.g. `[[package]]` array-of-tables in a Cargo workspace
    root `Cargo.toml`, which has no single `[package]` version) is not
    specifically handled and may be missed or mis-scoped. Single-package
    `Cargo.toml`/`pyproject.toml` files (the common case) are fully covered.

## CHANGELOG.md heading parsing

Two heading regexes drive parsing, applied line-by-line to `CHANGELOG.md`:

- **Unreleased detection**: `(?i)^#{1,3}\s*\[?unreleased\]?\s*$` — matches
  `## Unreleased`, `## [Unreleased]`, `### unreleased`, etc., case-insensitively.
- **Version heading detection**:
  `^#{1,3}\s*\[?v?([0-9][0-9A-Za-z.\-]*)\]?` — matches a level 1–3 markdown
  heading that starts (after optional `[` and optional `v`) with a digit,
  followed by dot/alphanumeric/hyphen characters. This covers:
  - Keep a Changelog style: `## [1.2.3] - 2026-01-01`, `## [1.2.3]`
  - Simple style: `## 1.2.3`, `## v1.2.3`
  - Pre-release suffixes: `## [1.2.3-rc.1]`

  Anything after the matched version on the same line (a date, a link
  reference, trailing punctuation) is ignored — the regex only anchors on
  the heading prefix.

**Documented false negatives** (headings that will NOT be recognized):

- Conventional-changelog-style headings that show a commit compare range or
  bare date with no visible version number, e.g.
  `## [compare/abc123...def456] (2026-01-01)` — there's no version-shaped
  token for the regex to anchor on. See `testdata/conventional-commits-style.md`
  for a concrete example and `TestParseChangelog_TestdataConventionalCommitsStyleIsFalseNegative`
  for the test that pins this behavior.
- A version embedded mid-sentence in a heading, e.g. `## Release of 1.2.3`
  — the version must be the first token after the optional `v`/`[` marker,
  not appear later in the heading text.
- Headings using a level deeper than `###` (e.g. `####`) are not matched;
  Keep a Changelog and virtually all real-world changelogs use `##` for
  version headings, so this is not expected to matter in practice.

Version comparison (`HasVersion`) strips a single leading lowercase `v` from
both the manifest version and each changelog entry before comparing, so
`1.2.3` in a manifest matches `v1.2.3` in a heading and vice versa.

## Findings

- **CD001** (blocker): the manifest's current version has no matching
  heading anywhere in `CHANGELOG.md`. This is the precise, high-confidence
  signal — it directly checks "is there an entry for this exact version."
- **CD002** (warning): `CHANGELOG.md` has no Unreleased/Unreleased-changes
  section, AND the top-most heading's version doesn't match the manifest's
  version. This is a weaker heuristic — a changelog might legitimately list
  versions in a different order, or a maintainer might not use an Unreleased
  section at all as a matter of style — so it's kept as a warning rather
  than a blocker. To reduce noise, `changelogdrift` only emits CD002 for a
  manifest when CD001 also fired for that same manifest (if the version has
  an exact matching heading, CD002's weaker "isn't the top entry" signal
  about the *same* manifest doesn't add useful information). Use `--strict`
  to fail the run on CD002 too.

## Exit codes

- `0`: no findings, or `CHANGELOG.md` doesn't exist in the target directory
  at all. A project without a changelog is a valid choice this tool doesn't
  second-guess — drift can only be checked *if* a changelog is present.
- `1`: at least one CD001 finding, or (with `--strict`) at least one CD002
  finding.
- `2`: usage error — no supported manifest with a version field found in the
  target directory, the target isn't a directory, an unknown flag was
  passed, or a manifest file exists but couldn't be parsed (e.g. malformed
  JSON in `package.json`).
