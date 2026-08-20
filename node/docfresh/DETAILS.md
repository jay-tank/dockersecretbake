# docfresh — Design Details

## Problem

READMEs and docs commonly tell a new contributor to run things: `npm run
build`, `npm run deploy`, set `DATABASE_URL`, pass `--verbose`. None of
this is checked against the actual codebase. A script gets renamed during
a refactor and the doc silently goes stale — the first person to hit it is
a new contributor who wastes time on a broken copy-pasted instruction.

## Scope (v0.1)

Three candidate signals were considered: npm scripts, CLI flags, and env
vars. v0.1 ships **only the npm-script rule** as the core, deterministic,
low-false-positive check — CLI flags require parsing arbitrary argument
parsers (no single source of truth) and were dropped from scope entirely.
Env vars got a minimal opt-in second rule since it was cheap to add once
the code-segment extraction machinery existed for the npm-script rule.

### Why npm scripts are the reliable case

`package.json`'s `scripts` block is an unambiguous, machine-readable
source of truth: a script either is or isn't a key in that object. There's
no equivalent single source of truth for CLI flags (they live in
hand-rolled arg parsers, `commander`/`yargs` configs, etc.) or for env vars
(scattered across `process.env.X` call sites) — which is why the env-var
rule requires the caller to supply the valid set explicitly, and why CLI
flags aren't attempted at all in v0.1.

### False-positive guard: code-only scanning

Both rules restrict matching to text that is already code-formatted in the
markdown — fenced code blocks and inline code spans — via
`src/internal/codeSegments.ts`. Prose like "you can npm run whatever
script fits your workflow" is never flagged, because flagging natural-
language mentions of "npm run" would produce far more noise than value.
This mirrors how a human reader distinguishes an actual instruction (shown
as code) from a passing mention (plain text).

### False-positive guard: token shape

- `NPM_RUN_RE` (`src/rules/staleNpmScripts.ts`) requires the script name
  to start with an alphanumeric character. This naturally excludes
  placeholders like `` `npm run <script-name>` `` or `` `npm run $SCRIPT` ``
  — both common in generic doc templates — without needing a placeholder
  denylist.
- `ENV_VAR_RE` (`src/rules/staleEnvVars.ts`) requires at least one
  underscore, excluding plain acronyms like `URL`, `ID`, `JSON` that
  appear in code for unrelated reasons.

## Architecture

- `src/internal/codeSegments.ts` — shared markdown-to-code-segments
  extraction, used by both rules. Returns `{ text, line }` pairs so
  violations can report an accurate line number.
- `src/rules/staleNpmScripts.ts` — the v0.1 core rule.
- `src/rules/staleEnvVars.ts` — the opt-in second rule.
- `src/checkDocs.ts` — orchestrates both rules and returns a merged,
  line-sorted `Violation[]`.
- `src/cli.ts` — thin CLI wrapper: reads `README.md`/`package.json` (or
  caller-specified paths), runs `checkDocs` (npm-script rule only — the CLI
  doesn't have a source for `validEnvVars` without further flags), prints
  results, and sets a process exit code (`0` clean, `1` stale found, `2`
  input error).
- `src/index.ts` — public export surface: `checkDocs`,
  `checkStaleNpmScripts`, `checkStaleEnvVars`, and their types.

## Non-goals (v0.1)

- CLI flag staleness checking — no reliable single source of truth,
  dropped from scope per the above.
- Fixing docs automatically — this is a checker, not a codemod.
- Following markdown links to other doc files — only the single file
  passed in is scanned.
