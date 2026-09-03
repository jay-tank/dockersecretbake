# Design details

## The gap

Reading an environment variable by name has no compiler or type-system
check on the name string in any of Go, JavaScript/TypeScript, or Python.
`os.Getenv("JWT_SECRET")` and `os.Getenv("JWT_SECERT")` are two completely
independent, syntactically valid calls — nothing errors, nothing warns.
If two different files in the same codebase were meant to read the *same*
variable but one has a typo, the typo'd read just silently returns an empty
string (Go, JS) or raises `KeyError`/returns `None` (Python, depending on
which call form is used) instead of the real value. When the variable in
question is security-relevant — `JWT_SECRET`, `API_KEY`, `ENCRYPTION_KEY` —
a typo'd read falling back to an empty string can silently disable signing,
auth, or encryption rather than crash loudly, which is the worst possible
failure mode: quiet, not loud.

Researched before building this (September 2026):

- **env-doctor-cli** and **dotenv-audit** — both scan source for
  `process.env`/similar usage and cross-reference it against a `.env`
  example/schema file, reporting variables the code reads that are
  missing/undocumented (or vice versa). This is the same shape of problem
  this workspace's own `envscribe` solves (documented drift between code and
  a `.env.example`). None of them compare env var name strings against each
  other for typo-shaped near-misses — they all need a second artifact (a
  `.env` file) as the source of truth to diff against.
- **typo-detector** (Scala) and similar generic Levenshtein-based typo
  libraries exist as building blocks, but are general-purpose string-typo
  utilities, not env-var-aware CLIs that scan source code, group by
  distinct name, and separate single-use vs multi-use occurrences the way
  this tool's EV001/EV002 split does.
- Package-manager **typosquatting detectors** (e.g. work cross-referencing
  npm/PyPI package names by edit distance) use the same core algorithm
  (Levenshtein distance ≤ 2 catches most real-world typos) but against a
  totally different corpus (published package names vs. a popularity
  ranking), not env var names read from a codebase's own source.
- This workspace's own **envscribe** (`.env.example` generation + drift
  gate — code vs. a `.env.example` file) and **envsage** (diffing two
  `.env`/config files against each other, without revealing values) both
  solve real, different problems in the same neighborhood, and neither one
  compares env var *names* used across source code against *each other*.

The gap envvartypogap fills: a small, offline, zero-dependency CLI that
collects every distinct env var name your code actually reads (Go, JS/TS,
Python), and — with no external file needed — flags every pair of those
names that are a plausible typo of one another, weighted by how many places
each name is actually used.

## Why edit distance 1–2, not more

Levenshtein distance 1 or 2 is the conventional cutoff for "plausibly a
typo, not a coincidence" in typo/typosquat detection generally (the same
range package-typosquat detectors use): a single dropped/added/swapped
character, or two. Distance 3+ starts admitting names that are genuinely
different words that happen to share some letters (`DB_HOST` vs
`DB_PORT` is already distance 2 in this scheme, near the edge — see the
worked example in docs/USAGE.md), so envvartypogap does not go higher and
risk drowning real findings in noise.

## Why EV001 vs EV002, not one flat check

- **EV001 (blocker)**: one of the two near-miss names is used in exactly
  one place in the *entire* scanned tree. A name used exactly once, that is
  also a 1–2-edit near-miss of a name used consistently elsewhere, is a
  strong, low-noise signal: legitimate env vars that really are distinct
  are almost always each referenced more than once (config loaded in more
  than one place, or at least read once and validated once). A name that
  shows up a single time, shaped almost identically to a well-established
  name, is exactly the shape a fat-fingered typo takes.
- **EV002 (warning)**: both names are each used multiple times. This is
  lower confidence — it's just as consistent with two legitimately
  different, intentionally similar-looking variables (`API_KEY` /
  `API_KEYS`, a singular credential vs. a comma-separated list of them) as
  it is with an old name and a renamed replacement that both stuck around
  in different parts of the codebase. envvartypogap does not try to guess
  which; it surfaces the pair for a human to glance at, and does not fail
  the build on it by default. Pass `--strict` to fail on EV002 too, once
  you've reviewed your codebase's existing near-misses and know none of
  them are noise.

## Where the exclusion-list line is drawn

`analyze.go`'s `exclusionPairs` is intentionally a **very short**, hard-coded
list of pairs that are universally-recognized, standard environment
variable name pairs whose near-miss shape is well known and essentially
never a typo in practice (`HTTP_PROXY`/`HTTPS_PROXY` and its lowercase
form, `no_proxy`). It is not a general "these look like intentional
variants" heuristic, and deliberately does **not** try to suppress
same-prefix pairs like `API_KEY`/`API_KEYS` (plural), `DB_HOST`/`DB_PORT`
(different suffix), or `TIMEOUT`/`TIMEOUT_MS` (unit suffix) — those are
exactly the pairs where being wrong in either direction (a real typo vs. a
deliberate variant) is genuinely ambiguous from text alone, and where a
tool that silently swallowed them would hide real bugs. envvartypogap's
answer to that ambiguity is severity (EV002, non-blocking by default), not
suppression. This is a judgment call, documented honestly here rather than
hidden behind a "smart" heuristic — if your codebase has a legitimate,
recurring near-miss pair that keeps showing up as noise, the fix is to add
it to `exclusionPairs` for your fork, or to review it once and move on
(EV002 doesn't block CI by default).

## How matching works (and its honest limits)

`scan.go` reads each recognized source file line by line and matches it
against a small, fixed table of regexes (`envReadPatterns`), one per call
shape documented in README.md. This is text-pattern matching, not a
parser: it has no notion of comments, string interpolation, or scope beyond
a single line, and does not build or use an AST for any of the three
languages. A full AST-based analysis (real Go `go/ast`, a JS/TS parser, a
Python parser) would close some of the gaps below, but is a much larger
undertaking — three separate parser dependencies or hand-rolled parsers —
than a v0.1 needs, and the actual call shapes for reading an env var are
simple and regular enough (`fn("LITERAL_NAME")` roughly) that regex
extraction catches the overwhelming majority of real-world usage reliably.

### Known false negatives (things envvartypogap will miss)

- An env var name built dynamically — string concatenation, an f-string, a
  template literal, a variable, a config-driven prefix
  (`os.Getenv(prefix + "_SECRET")`) — is never matched; only a literal
  string argument is recognized. This is the single biggest gap: any
  codebase using computed env var names for multi-tenant/per-environment
  config will have those reads invisible to envvartypogap entirely.
- A name read via a wrapper/helper function (`getSecret()` that internally
  calls `os.Getenv("JWT_SECRET")`) is only visible at the actual call site
  inside that helper, not anywhere the helper itself is called — which is
  usually fine (the helper is defined once) but means a codebase that
  wraps *different* env vars behind similarly-named helper functions per
  call site won't get extra help from those call sites.
- Call shapes outside the documented table (Ruby's `ENV["X"]`, a
  `.env`-loading library's own custom getter, a config framework's
  `settings.get("X")` indirection) are not recognized at all — v0.1 is
  Go/JS-TS/Python only, as scoped.
- Bash/shell env reads (`$JWT_SECRET`, `${JWT_SECRET}`) are not recognized;
  this is a source-code-in-Go/JS/Python tool, not a shell-script scanner.

### Known false positives (things envvartypogap might over-flag)

- A commented-out env var read (`// secret := os.Getenv("JWT_SECRET")`) is
  still matched, since envvartypogap does no comment stripping. This is
  low-cost to dismiss on review and rare in practice.
- A name that appears in a string that happens to match the regex shape but
  isn't really a "read" in the security-relevant sense (e.g. it's in a test
  fixture asserting on a hard-coded fallback path) is still counted as an
  occurrence. envvartypogap doesn't distinguish production code paths from
  test code paths — treat a finding entirely inside test fixtures as likely
  lower-stakes, and use directory exclusion at the shell level (scan `src/`
  not `.`) if test noise matters to your codebase.
- Two genuinely different, intentionally near-miss names that are each used
  more than once will surface as EV002 (not EV001, so non-blocking by
  default) — see "Where the exclusion-list line is drawn" above.

These trade-offs are the deliberate v0.1 scope: honest, fast,
zero-dependency pattern matching across three of the most common languages
env vars show up in, not a semantic analyzer. A future version could add
tree-sitter-based parsing per language to close the dynamic-name and
wrapper-function gaps without changing the CLI's input/output contract.

## Data model

`scan.go` walks the source tree and returns one `Occurrence` per matched
call site (`Name`, `File`, `Line`, `Lang`). `levenshtein.go` implements the
classic Wagner–Fischer dynamic-programming edit-distance algorithm from
scratch (two rolling rows, no external dependency). `analyze.go` groups
occurrences by distinct name, then compares every pair of distinct names,
applying the exclusion list and the EV001/EV002 severity split described
above. `report.go` renders the resulting `[]Finding` as either human-
readable text or JSON.
