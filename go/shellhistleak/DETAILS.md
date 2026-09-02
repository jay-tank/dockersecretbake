# DETAILS

## The gap this fills, honestly

Shell history files are an under-discussed but extremely common secret-leak
surface. Developers routinely pass credentials directly on the command
line — `curl -H "Authorization: Bearer ..."`, `export
AWS_SECRET_ACCESS_KEY=...`, `mysql -uroot -pRealPassword`, `psql
"postgres://user:realpassword@host/db"`, `git clone
https://user:token@github.com/...` — and the interactive shell records that
exact command, secret and all, into `~/.bash_history`, `~/.zsh_history`, or
fish's `fish_history`, permanently, by default, with no prompt and no
opt-out most users are aware of. Unlike a `.env` file or a source file,
nobody has to `git add` anything for this to happen: it happens
automatically, the moment the command is run, purely as a side effect of
using the shell interactively.

This is a genuinely different, local-machine-specific exposure surface
from anything else in this workspace's package lineup: `dotenvleak` checks
whether a `.env` file is tracked/leak-prone in a **git working tree**;
`shellhistleak` checks a **shell history file**, which has nothing to do
with git at all and is not scoped to any repository. The two never
overlap.

## Prior art: is anything already doing exactly this?

**gitleaks** and **truffleHog** are the two most established open-source
secret scanners. Both are, fundamentally, generic content scanners: they
apply a large set of regex and/or entropy-based detectors across files —
git history and working-tree files for gitleaks; git history plus several
non-git sources (filesystem paths, S3, Docker images, and more, with live
credential verification) for truffleHog. Neither tool's documentation
describes shell-history-specific detection as a first-class feature:
there is no built-in awareness of `curl -H`, `export VAR=`,
`-p`/`--password` flags, or connection-string URLs *as shell-history
idioms specifically* — distinct from "a string that happens to look like a
secret by regex/entropy, wherever it's found." If you point gitleaks or
truffleHog at a `.bash_history` file directly, their generic detectors
will likely catch some lines (an AWS key literal, for instance, matches
gitleaks' AWS rule regardless of which file it's in) — but that's the
generic detector doing generic content matching, not a documented,
purpose-built understanding of shell-history command shapes. Neither
tool's README or rule documentation mentions `.bash_history`/`.zsh_history`
/`fish_history` as a supported or intended target.

One purpose-built tool does exist in this space: **PassDetective**, a Go
tool that scans bash and zsh shell command history to find passwords and
other secrets. It is real, relevant prior art and the closest existing
match to this idea. `shellhistleak` was still worth building because it
differs in concrete, documented ways:

- **Format coverage**: PassDetective targets bash/zsh. `shellhistleak`
  additionally parses fish's `fish_history` format explicitly — a
  YAML-like `- cmd: <command>` structure, not plain newline-separated
  text — via a dedicated parser (`ParseFish` in `parse.go`), not a
  generic-text fallback.
- **Named, scoped detectors**: `shellhistleak` documents exactly five
  pattern classes it targets (`detect.go`: `DetAuthHeader`,
  `DetConnString`, `DetGitCredURL`, `DetSecretExport`, `DetPasswordFlag`),
  each with its own regex and confidence tier, rather than a general
  password/secret heuristic.
- **Redaction discipline**: every finding — text or JSON — shows only the
  detector type and the last 4 characters of the matched value, never the
  full secret (see "Redaction policy" below). This is a deliberate,
  auditable guarantee (`Redact()` in `detect.go`, verified in
  `detect_test.go` and the integration tests), not just a display
  convention.
- **Two-tier severity + `--strict`**: high-confidence patterns (`SH001`)
  fail by default; lower-confidence patterns (`SH002`) are informational
  unless `--strict` is passed, an explicit precision/recall dial.
- **JSON output**: machine-readable output for CI/tooling integration.

None of this makes `shellhistleak` strictly "better" than PassDetective —
it is a different, narrower, more explicitly-scoped implementation of a
closely related idea, built independently and documented honestly as
such, not marketed as filling an empty gap that already has an occupant.

## What `shellhistleak` does NOT do

- It cannot know whether a detected secret is still valid, active, or has
  already been rotated. It is lexical pattern matching over historical
  command **text**, nothing more.
- It does not rotate, revoke, or otherwise act on any credential it finds.
  It is detection-only.
- It does not remove the offending line from the history file. Deleting a
  history line does not undo the fact that the secret was already written
  to disk (and potentially already synced/backed up) the moment the
  command ran — remediation always has two independent steps, both
  necessary:
  1. **Clean the history** — `history -c` (bash/zsh, clears the in-memory
     session history; still requires also editing or truncating the
     on-disk history file for a persistent fix) or directly edit/delete
     the offending line(s) from `~/.bash_history` / `~/.zsh_history` /
     `~/.local/share/fish/fish_history`.
  2. **Rotate/revoke the actual credential** at its source (the API
     provider, database, git host, etc.) — this is the step that actually
     neutralizes the exposure, since the secret has already been
     persisted to disk regardless of what happens to the history file
     afterward, and may already be in a backup or dotfiles sync that
     predates the cleanup.

## Detectors, precisely

For every parsed history line (`parse.go`), `DetectLine` (`detect.go`) runs
five independent regex-based detectors. A single line can trigger more
than one.

**High confidence — `SH001` (blocker):**

- **`auth-header`** — a `curl`/`wget`-style `-H`/`--header` flag carrying
  an `Authorization: Bearer <token>` or `Authorization: Basic <base64>`
  value, or an `X-Api-Key: <value>`-shaped header. Regex:
  `(?:-H|--header)[= ]+['"]?(Authorization:\s*(?:Bearer|Basic)\s+(\S+)|X-Api-Key:\s*(\S+))`,
  case-insensitive; a trailing quote character left over from shell
  quoting in the recorded line is trimmed from the captured value before
  redaction.
- **`conn-string`** — a `scheme://user:password@host` connection string
  for a common data-store/broker scheme (`postgres`, `postgresql`,
  `mysql`, `mongodb`/`mongodb+srv`, `redis`/`rediss`, `amqp`/`amqps`).
- **`git-cred-url`** — a `git clone` or `git remote add <name> <url>`
  invocation whose URL embeds `user:token@host` credentials.

These three are high-confidence because their syntactic shape essentially
never occurs by accident or as a placeholder — a real `Bearer` token, a
real connection-string password segment, or a real embedded git credential
is, definitionally, a value someone intended to authenticate with.

**Lower confidence — `SH002` (warning, opt-in fail via `--strict`):**

- **`secret-export`** — an `export VAR=value` or bare `VAR=value`
  assignment where `VAR` contains (case-insensitive) `PASSWORD`, `SECRET`,
  `TOKEN`, `API_KEY`, `APIKEY`, `PRIVATE_KEY`, `ACCESS_KEY`, or `AUTH`, and
  `value` is non-trivial (see placeholder rules below). Lower confidence
  because a variable named e.g. `AUTH_MODE` or `SECRET_LOG_LEVEL` can be
  entirely benign despite matching the marker list — the same
  high-recall/lower-precision trade-off this workspace's `dotenvleak`
  documents for its own key-name heuristic.
- **`password-flag`** — a `-p`/`--password` flag immediately followed by a
  literal value: `--password=X`, `--password X`, or mysql's no-space
  `-pX` idiom. A **bare trailing `-p`** (mysql's interactive
  password-prompt idiom, e.g. `mysql -u root -p`) is deliberately **not**
  matched — no literal value follows it, so there is nothing to have
  leaked. Lower confidence because occasionally the "value" captured is a
  short benign token (a flag-adjacent word) rather than a real password.

## Placeholder / non-secret filtering

A captured value is treated as **not** a real secret (and excluded from
findings) if it is: empty; a shell variable reference (`$VAR`, `${VAR}`);
wrapped in angle brackets (`<your-secret-here>`); an exact case-insensitive
match against a small known placeholder list (`xxx`, `changeme`,
`change_me`, `change-me`, `your-key-here`, `placeholder`, `todo`, `tbd`,
`n/a`, `na`, `password`, `secret`, `test`, `redacted`); or composed
entirely of repeated `x` characters. This mirrors `dotenvleak`'s documented
placeholder-filtering approach in this same workspace.

## Redaction policy

`Redact()` (`detect.go`) is the single choke point every finding's
user-visible text passes through: it returns the matched value with every
character masked (`*`) except the last 4, or fully masked if the value is
4 characters or shorter. This applies identically to text and JSON output.
The raw, unredacted value is held only transiently inside a `Detection`
struct during matching and is never written to stdout, stderr, or the
JSON payload — verified by `TestScanFile_NoFindingsContainFullSecret` and
the CLI integration tests, which assert the literal fixture secret strings
never appear anywhere in rendered output.

## Format parsing, precisely

- **Bash / plain zsh**: one command per non-blank line (`ParseBashOrZsh`
  in `parse.go`). Line numbers reflect the 1-based position in the raw
  file, including blank lines, so a finding's reported line number matches
  what a text editor would show.
- **Zsh extended history**: when `setopt EXTENDED_HISTORY` is active, zsh
  prefixes each line with `: <epoch>:<duration>;` metadata before the
  actual command. This prefix is detected and stripped (regex `^:
  *\d+:\d+;`) before pattern matching runs, so detectors see the real
  command text either way. Format auto-detection sniffs for this prefix
  on the first non-blank line when the filename itself is ambiguous.
- **Fish (`fish_history`)**: a YAML-like format, one entry per command,
  shaped as `- cmd: <command>` followed by metadata lines like `when:
  <timestamp>`. `ParseFish` targets the `- cmd:` line specifically via a
  dedicated regex rather than treating the file as plain text or as fully
  general YAML (which fish's own history format does not strictly
  conform to in all versions); it also un-escapes fish's `\n` embedded-
  newline convention within a single logical command.

Format is auto-detected from the filename first (`bash_history`,
`zsh_history`, `fish_history` substrings), falling back to a content sniff
for ambiguous filenames. `--format=bash|zsh|fish` overrides detection
entirely when scanning a file under an unconventional name.

## Known false-positive / false-negative limits

This is honest, not exhaustive:

- **False positives**: a benign variable named `AUTH_TOKEN_REFRESH_RATE`
  or similar will trigger `secret-export` (`SH002`) purely on name
  matching. A `-p` flag on some unrelated CLI tool where `-p` means
  something other than "password" (e.g. `-p` for "port" or "parallel" in
  some tools) followed by a literal value will also be flagged as
  `password-flag` (`SH002`) — this is why it's a warning tier, not a
  blocker.
- **False negatives**: a secret split across multiple shell tokens, built
  up via string concatenation, piped in from a file (`--password-file`),
  read from an environment variable already set outside the recorded
  command, or passed through an alias/function that hides the literal
  argument, will not be caught — `shellhistleak` only sees the literal
  text of the recorded history line, not runtime shell state. A
  credential passed via a flag name not covered by the five detectors
  above (e.g. a tool-specific `--token` flag with no `Authorization`
  header framing) is also not caught in v0.1.
- **No liveness/validity check**: unlike truffleHog's verification
  feature, `shellhistleak` never contacts any external service to confirm
  whether a detected value is a real, currently-valid credential. A
  finding means "this looks secret-shaped," not "this is confirmed live."

## Sources consulted

- PassDetective (Go tool scanning bash/zsh shell command history for
  passwords and secrets) — closest existing prior art; see the honest
  comparison above.
- Gitleaks and TruffleHog project documentation (rule-first regex/entropy
  scanning of git history/working trees, and truffleHog's additional
  non-git-source + live-verification scanning) — neither documents
  shell-history-specific detection as a first-class feature.
