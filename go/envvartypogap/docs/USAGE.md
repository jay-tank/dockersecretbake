# Usage

## CLI

```sh
envvartypogap scan <source-dir> [--json] [--strict]
```

`<source-dir>` is walked recursively; `.git`, `node_modules`, `vendor`, and
`__pycache__` directories are skipped automatically. No second input file
is needed — envvartypogap compares the env var names it finds in your
source tree against each other, not against a `.env` file.

- `--json` renders findings as a JSON array instead of the default
  human-readable text.
- `--strict` also fails the build (exit `1`) when only EV002 (warning)
  findings are present. Without it, EV002-only runs exit `0`.

## Exit codes

| Code | Meaning                                                          |
|------|-------------------------------------------------------------------|
| 0    | No findings, or warnings only (EV002) without `--strict`           |
| 1    | At least one EV001 blocker, or (with `--strict`) any EV002 warning |
| 2    | Usage error: directory not found, not a directory, or no recognized source files found |

## CI wiring (GitHub Actions)

```yaml
- name: Check for env var name typos
  run: |
    go install github.com/jay-tank/envvartypogap@latest
    envvartypogap scan ./src
```

A non-zero exit fails the job on any blocker finding (EV001). Add
`--strict` once you've reviewed your codebase's existing EV002 warnings and
confirmed none of them are legitimate distinct variables, to also gate on
those going forward. Keep `--json` output as a build artifact if you'd
rather track warnings over time without gating merges on them.

## Interpreting findings

- **EV001** — one of the two near-miss names is used in exactly one place
  across the whole scanned tree, and it's a 1–2-edit near-miss of a name
  used elsewhere. Go to that single occurrence, confirm whether it's a
  typo of the more-widely-used name, and if so, fix the spelling (do not
  rename the well-established name to match the typo).
- **EV002** — both names are each used in more than one place. Read both
  sets of occurrences and decide: are these genuinely two different
  variables (a common one, e.g. `API_KEY` vs. the deliberately-pluralized
  `API_KEYS`), or an old name and its renamed replacement that both stuck
  around? If the latter, consolidate on one name across the codebase; if
  the former, no action needed — this finding will keep appearing on every
  scan unless you add the pair to `exclusionPairs` in your fork (see
  DETAILS.md) or accept it as expected noise.

## Try it against the bundled example

```sh
git clone https://github.com/jay-tank/envvartypogap
cd envvartypogap
go run . scan examples/src
```

This reports one EV001: `examples/src/auth.go` reads `JWT_SECRET` in three
places, and `examples/src/legacy.py` reads the typo'd `JWT_SECERT` in one —
matching the comments in those files.

## Known limitation: literal names only

envvartypogap's regex matching only recognizes a literal string argument to
each documented call shape (see README.md). An env var name built
dynamically — string concatenation, an f-string, a template literal, or a
variable — is invisible to the scanner; see DETAILS.md for the full list of
known false-negative/false-positive cases. Workaround: keep security-
relevant env var names as direct string literals at the read site (which is
also generally better practice for grep-ability), or treat any dynamically-
built names in your codebase as needing manual review that this tool can't
help with.
