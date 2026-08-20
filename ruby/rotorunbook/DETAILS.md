# Details

## The gap

Ops/SRE teams maintain runbooks as free-text Markdown. They drift silently:

- An env var the runbook tells you to export was renamed or removed months
  ago.
- A config path the runbook tells you to edit was moved or renamed in a
  refactor.
- A CLI command in the runbook uses flag syntax from a tool version your
  team no longer runs (classic case: AWS CLI v1 vs v2 flag renames).

None of this is caught by a spellchecker or a Markdown linter, and nobody
re-reads every runbook line-by-line after every infra change. The result
is a document that looks authoritative and is actively wrong exactly when
it matters most — mid-incident.

This is distinct from `rotwatch` (tracks credential *age*/overdue-rotation
from a JSON manifest — a "when to rotate" scheduling concern) and from
every other existing package in this portfolio, none of which parse
runbook *content* for drift against env/file/tooling ground truth.

## Why deterministic, not LLM-based

All three checks are plain parsing + set-membership / file-existence /
list-membership comparisons against a manifest the team already has
reason to maintain (their actual env var list, their repo, their tool
flag deprecation notes). No fuzzy matching, no false-positive-prone
heuristics — a finding means the manifest and the runbook text
provably disagree.

## Scope of v0.1

- Markdown parsing: YAML frontmatter is not parsed for check purposes;
  fenced code blocks are language-tagged (`bash`/`sh`/`shell`/`zsh`/
  `console`) to isolate commands from prose.
- Env var regex requires an ALL_CAPS identifier of 3+ chars to avoid
  matching positional shell params (`$1`) or short noise.
- File path regex requires backtick-quoting and at least one path
  separator, to avoid flagging arbitrary code-styled prose.
- Stale-flag check only looks at the first word of each `&&`/`;`/`|`
  separated shell segment as the "command", after stripping leading
  `VAR=value` assignments.
- No network calls, no shelling out to real tools — everything is
  manifest-driven so it runs safely and fast in CI.

## Deliberately out of scope for v0.1

- Checking whether an env var's *value* is still valid (only existence
  in the manifest).
- Resolving relative file paths against multiple candidate roots.
- Understanding subcommand-specific flag semantics (a stale flag is
  flagged for the top-level command regardless of subcommand).
