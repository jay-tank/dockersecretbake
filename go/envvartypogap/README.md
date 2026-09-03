# envvartypogap

Find environment variable names read in your source code that are a
near-miss typo of another env var name read elsewhere in the same codebase.

Reading an env var by name — `os.Getenv("JWT_SECRET")`,
`process.env.JWT_SECRET`, `os.environ["JWT_SECRET"]` — has no compiler check
on the name string. Misspell it in one file (`JWT_SECERT`) and you silently
create a *second*, unrelated variable: no error, no crash, just an empty
string or `undefined` where a real value was expected. When the misspelled
variable is security-relevant (a `JWT_SECRET`/`API_KEY`/`ENCRYPTION_KEY`
falling back to `""`), that can silently disable a security check rather
than fail loudly. envvartypogap makes this a deterministic, CI-friendly
check by collecting every env var name read across your codebase and
cross-referencing every pair of distinct names for typo-shaped near-misses.

## What it checks (v0.1)

envvartypogap collects every distinct env var name found across all scanned
files (with every file:line occurrence), then compares every **pair** of
distinct names by Levenshtein edit distance:

- **EV001** (blocker) — a near-miss pair (edit distance 1 or 2) where **one**
  of the two names is used in only a single location across the whole
  codebase. A strong signal that the single-use name is a typo of the
  more-widely-used one.
- **EV002** (warning) — a near-miss pair where **both** names are used in
  multiple locations. Lower confidence: could be two legitimately different
  variables that just happen to look similar (`API_KEY` vs `API_KEYS`).
  Worth a human glance, not an automatic "delete this" — see
  [exit codes](#exit-codes) for how to treat this in CI.

A short, hard-coded exclusion list suppresses a handful of extremely common,
clearly-intentional near-miss pairs (e.g. `HTTP_PROXY`/`HTTPS_PROXY`). See
[DETAILS.md](DETAILS.md) for exactly where that line is drawn — it is
deliberately short; envvartypogap does not try to guess "obviously fine"
prefix/suffix variants beyond a few universally-recognized ones.

## What it scans

envvartypogap recognizes a small, documented set of common env-var-read call
shapes via text-pattern matching (not an AST or type-checker):

| Language       | Recognized call shapes                                          |
|----------------|-------------------------------------------------------------------|
| Go             | `os.Getenv("X")`, `os.LookupEnv("X")`                             |
| JavaScript/TS  | `process.env.X`, `process.env["X"]`, `process.env['X']`          |
| Python         | `os.environ["X"]`, `os.environ.get("X")`, `os.getenv("X")`       |

This is intentionally a small, honest set, not an exhaustive catalogue. See
[DETAILS.md](DETAILS.md) for exactly how matching works and its known
false-positive/false-negative cases (e.g. an env var name built via string
concatenation or passed as a variable is never matched).

## Install

```sh
go install github.com/jay-tank/envvartypogap@latest
```

## Usage

```sh
envvartypogap scan ./src
envvartypogap scan ./src --json
envvartypogap scan ./src --strict
```

Exit codes: `0` clean or warnings-only (EV002), `1` at least one blocker
finding (EV001), or (with `--strict`) any warning too, `2` usage/IO error
(directory not found, no recognized source files). See
[docs/USAGE.md](docs/USAGE.md) for CI wiring and how to read findings.

## How this differs from envscribe / envsage

This workspace already has two other env-var tools with adjacent-sounding
names but different jobs:

- **envscribe** generates/maintains a `.env.example` file from env reads
  found in code, and fails CI if code reads a var not documented there. It
  compares code **against a `.env.example` file**.
- **envsage** diffs two `.env`/config files against each other (e.g. staging
  vs prod) and reports what changed, without revealing secret values. It
  compares **one config file against another config file**.

**envvartypogap does neither.** It never reads a `.env` file at all — it
compares env var **name strings found in source code against each other**,
looking specifically for typo-shaped near-misses between names that appear
to mean the same thing. See [DETAILS.md](DETAILS.md) for the full gap
analysis and prior-art search.

## Scope

envvartypogap reads plain source files under a directory (skipping `.git`,
`node_modules`, `vendor`, `__pycache__`) via regex-based text extraction — no
AST, no per-language parser, no dynamic name resolution. It answers one
narrow, high-value question: *of all the env var names my code reads, which
pairs look like the same variable, misspelled?*

## License

MIT — see [LICENSE](LICENSE).
