# Usage

```
shellhistleak scan [file...] [--json] [--strict] [--format=bash|zsh|fish]
```

`scan` with no `file` arguments scans whichever of the current user's
default shell history files exist:

- `~/.bash_history`
- `~/.zsh_history`
- `~/.local/share/fish/fish_history`

Pass one or more explicit paths to scan specific files instead (any
filename works — format is auto-detected, or forced with `--format`).

## Flags

- `--json` — emit findings as a JSON array instead of human-readable text.
  Empty result is `[]`.
- `--strict` — also treat `SH002` (lower-confidence) findings as a failing
  condition (exit 1). Off by default.
- `--format=bash|zsh|fish` — force the parser format for **all** given
  files, instead of auto-detecting per file from filename/content. Useful
  when scanning a copy of a history file under a non-standard name (e.g.
  a backup like `bash_history.bak`).

## Exit codes

| Code | Meaning |
|---|---|
| `0` | No blocker findings (and no `SH002` findings if `--strict` was passed) |
| `1` | At least one blocker finding (`SH001`), or an `SH002` finding under `--strict` |
| `2` | Usage error: no history file found/given, a given path is missing or unreadable, or an unrecognized flag |

## Findings

| Rule | Detector | Severity | Meaning |
|---|---|---|---|
| `SH001` | `auth-header` | blocker | `-H`/`--header` carrying an `Authorization: Bearer/Basic` or `X-Api-Key:` value |
| `SH001` | `conn-string` | blocker | `scheme://user:password@host` connection string with embedded credentials |
| `SH001` | `git-cred-url` | blocker | `git clone`/`git remote add` URL with embedded `user:token@host` credentials |
| `SH002` | `secret-export` | warning (opt-in) | `export VAR=value` / bare `VAR=value` where `VAR` looks secret-named |
| `SH002` | `password-flag` | warning (opt-in) | `-p`/`--password` flag followed by a literal value |

Full rationale for each detector, the redaction policy, and documented
false-positive/negative limits are in [../DETAILS.md](../DETAILS.md).

## Example output

Text (default):

```
$ shellhistleak scan ~/.bash_history
[SH001] BLOCKER: /home/jay/.bash_history:842: Authorization/API-key header (redacted: ******************************7890)
[SH002] WARNING: /home/jay/.bash_history:901: secret-named variable assignment (redacted: ***************************90AB)

2 finding(s)
```

JSON:

```
$ shellhistleak scan ~/.bash_history --json
[
  {
    "rule": "SH001",
    "severity": "blocker",
    "detector": "auth-header",
    "sourceFile": "/home/jay/.bash_history",
    "line": 842,
    "format": "bash",
    "message": "/home/jay/.bash_history:842: Authorization/API-key header (redacted: ******************************7890)",
    "redactedSecret": "******************************7890"
  }
]
```

The `redactedSecret` field (and every rendered message) never contains the
full matched value — only the detector's shape and the last 4 characters.

## Remediation

A finding means a secret was written to your shell history file. Two
independent steps are required — deleting the history line alone does
**not** undo the fact that the secret was already persisted to disk (and
possibly already synced or backed up):

1. **Clean the history file.** `history -c` clears the *current session's*
   in-memory history (bash/zsh); it does not by itself rewrite the on-disk
   file. To actually remove the offending line(s) from disk, edit
   `~/.bash_history` / `~/.zsh_history` / `~/.local/share/fish/fish_history`
   directly (e.g. `sed -i '842d' ~/.bash_history` for a known line number —
   re-run `shellhistleak scan` afterward to confirm), or use your shell's
   own history-deletion mechanism (fish: `history delete --exact --case-
   sensitive -- '<command>'`).
2. **Rotate or revoke the actual credential** at its source (cloud
   provider, database, git host/PAT settings, etc.). This is the step
   that actually neutralizes the exposure — the secret has already been
   on disk since the moment the command ran, regardless of what you do to
   the history file afterward.

## CI / periodic check example

`shellhistleak` scans a local file, not a repository, so it isn't a
typical CI-on-push check — but it's useful as a scheduled/onboarding
check on developer machines or CI runner images that accumulate shell
history across jobs:

```sh
shellhistleak scan ~/.bash_history ~/.zsh_history || {
  echo "shellhistleak found a blocking issue in shell history — see above." >&2
  exit 1
}
```

## What this does NOT do

- It does not know whether a detected value is still a live, valid
  credential — it only judges whether a value *looks* secret-shaped.
- It does not rotate, revoke, or delete anything on its own — detection
  only. See "Remediation" above for the two manual steps required.
- It does not scan git repositories, `.env` files, or source code — for
  those, see this workspace's `dotenvleak`, or gitleaks/truffleHog for
  git-history scanning.
