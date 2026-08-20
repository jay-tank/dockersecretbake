# Design details

## The gap

Feature-flag platforms (LaunchDarkly, Unleash, Flagsmith, Split, ConfigCat,
GrowthBook) all manage flag *state* — percentage rollout, targeting rules,
kill switches — and several ship a "stale flag" view inside their own SaaS
dashboard, built from data their SDK reports back at runtime. That solves a
different problem than the one this tool solves: none of it looks at your
actual source code to tell you which specific `if`/`else` branches are now
dead and safe to delete, and none of it runs as an offline, zero-dependency
CLI you can gate a CI job with.

Researching adjacent open-source tools before building this (August 2026):

- **Uber Piranha** — the closest prior art. It does combine static source
  analysis with an external flag-state input to strip dead branches, but it
  is a source-to-source *refactoring* engine (it rewrites your code), scoped
  to Java, Swift, and Objective-C, and requires per-project rule
  configuration (an XML "properties" file describing your specific flag
  API's shape) rather than a small set of built-in, documented call-shape
  patterns. It doesn't offer a "report findings with an exit code for CI"
  mode targeting Go/JS/TS/Python out of the box.
- **kromiii/stale-flag-detector** — detects unused flags, but by calling the
  Unleash *API* to see which flags exist/are stale on the platform side; it
  does not scan source code for call sites at all.
- **ConfigCat's stale-flag CLI/GitHub Action** — finds flag references in
  code that were *removed from the ConfigCat dashboard*, tied specifically
  to the ConfigCat platform's own export format and workflow.
- **FlagShark** — a GitHub App/SaaS product that watches PRs for flag
  add/remove events using tree-sitter parsing of TS/JSX; not a standalone,
  offline CLI, and not built to cross-reference an arbitrary flag-state
  export against multi-language source.
- **fallow** — a broader "codebase intelligence" static-analysis product
  covering feature flags among many other signals (duplication, complexity,
  boundaries); flag staleness is one small feature of a much larger paid
  tool, not a focused, zero-dependency, single-purpose CLI.

The gap flagstale fills: a small, offline, zero-dependency CLI that takes
(a) your source tree and (b) a generic flag-state export any platform can
produce, and reports — with a scriptable exit code — exactly which
`if`/`else` branches are dead, across Go, JavaScript/TypeScript, and Python,
without requiring per-project configuration, an API token, or a runtime
agent.

## Why three checks, not more

- **FS001** and **FS002** are the two lifecycle end-states where a flag
  check has genuinely stopped being conditional: 100% rollout (branch
  always true) and permanent kill (branch always false). Both are blockers
  because the dead code is provably dead given what the flag platform
  itself reports — there's no ambiguity to resolve by hand before acting.
- **FS003** is deliberately a warning, not a blocker: a flag key with no
  entry in the state file is *usually* a deleted flag whose code was never
  cleaned up, but it can also be a state-file export that's simply
  incomplete, or a flag key computed differently than the platform's
  canonical name. Blocking a build on an ambiguous signal would make
  flagstale unsafe to adopt in CI; surfacing it as a warning (with `--json`
  for tracking in review) is the safer default. See docs/USAGE.md for the
  full exit-code table.
- **Active is deliberately silent.** A flag mid-rollout or being toggled for
  targeting is exactly the case where the `if`/`else` split still matters —
  flagging it would be pure noise.

## How matching works (and its honest limits)

`scan.go` reads each recognized source file line by line and matches it
against a small, fixed table of regexes (`flagCallPatterns`), one per SDK
call shape documented in README.md. This is text-pattern matching, not a
parser: it has no notion of comments, strings, or scope beyond a single
line, and does not build or use an AST for any of the three languages.

For a call that appears on a line recognized as an `if`/`elif` condition,
flagstale then determines whether the branch has a paired `else`:

- **Go and JavaScript/TypeScript** (brace-delimited): it walks forward from
  the `if` line tracking `{`/`}` depth character-by-character, and once the
  opened block's depth returns to zero, checks whether an `else` starts
  immediately after (same line, e.g. `} else {`) or on the next non-blank
  line.
- **Python** (indentation-delimited): it walks forward from the `if` line
  and compares each subsequent non-blank line's leading whitespace to the
  `if` line's; the next line at the *same* indentation is checked for
  `elif`/`else`.

### Known false negatives (things flagstale will miss)

- A flag key built dynamically — string concatenation, an f-string, a
  variable, a config lookup — is never matched; only a literal string
  argument is recognized.
- A flag call split across multiple lines (e.g. a long argument list that
  wraps) is not recognized as an if-condition even if it is one, because
  the if-condition check is line-local.
- A flag call used as one term of a larger boolean expression on the same
  line (`if flags.IsEnabled("x") && otherCond {`) is still recognized as an
  if-condition and paired with any `else`, but the "the whole branch is
  dead" conclusion is only exactly correct when the flag call is the sole
  condition — flagstale does not evaluate the rest of the expression. Treat
  such findings as "review this branch", not "delete on sight".
- SDK call shapes outside the documented table (a custom wrapper function,
  a different platform's SDK method name) are not recognized at all.
- A flag check behind a helper function (`isNewCheckoutEnabled()` that
  internally calls `flags.IsEnabled("new-checkout")`) is invisible at the
  call site that actually branches on it.

### Known false positives (things flagstale might over-flag)

- A commented-out flag check (`// if flags.IsEnabled("x") {`) is still
  matched, since flagstale does no comment stripping. In practice this is
  rare (dead commented code) and low-cost to dismiss on review.
- A flag key that happens to collide with an identically-named flag on a
  different platform/environment sharing one state file will be
  cross-referenced against whichever status that file lists, which may not
  be accurate for the environment the code actually runs in. Keep
  environment-specific state files if this matters to you.

These trade-offs are the deliberate v0.1 scope: honest, fast,
zero-dependency pattern matching over three of the most common languages
feature flags show up in, not a semantic analyzer. A future version could
add tree-sitter-based parsing per language to close the multi-line and
helper-function gaps without changing the CLI's input/output contract.

## Data model

`state.go` decodes the flag-state export into a flat `map[string]Status`
with exactly three recognized values (`fully_rolled_out`, `killed`,
`active`); any other status string is a parse error rather than a silently
ignored flag, since a typo'd status should not be able to sneak a
should-be-blocking finding a past reviewer.

`scan.go` walks the source tree and returns one `FlagCheck` per matched call
site, carrying enough context (`IsIfCond`, `HasElse`) for `rules.go` to
render the exact-branch-level guidance in each Finding's message.
