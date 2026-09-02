# shellhistleak

A small, dependency-free Go CLI that scans shell history files
(`.bash_history`, `.zsh_history` — plain and extended format — and fish's
`fish_history`) for **secret-shaped values passed as literal command-line
arguments**, e.g.:

```sh
curl -H "Authorization: Bearer sk-live-abc123..." https://api.example.com/
export AWS_SECRET_ACCESS_KEY=AKIA...reallongsecret...
mysql -uroot -pMyRealDatabasePassword
psql "postgres://user:realpassword@db.example.com/mydb"
git clone https://user:ghp_realtoken@github.com/org/private-repo.git
```

Every one of these persists **forever** in the shell's history file the
moment the command is run — even though the secret was never meant to be
stored anywhere. History files are routinely synced (dotfiles repos,
backups, `rsync`/`scp` of a home directory) and readable by anyone with
local or backup access, long after the command itself is forgotten.

## Why this, when gitleaks/truffleHog already exist?

They scan git history, working trees, and (for truffleHog) some non-git
sources like S3/Docker images — arbitrary file content, broadly. Neither
ships shell-history-aware detection as a first-class, documented feature:
recognizing `curl -H`, `export VAR=`, `-p`/`--password` flags, or
connection-string URLs specifically as shell-history idioms. If pointed at
a `.bash_history` file, their generic secret regex/entropy detectors would
catch some of the same lines by coincidence, not by design.

One purpose-built tool, **PassDetective**, does exist for scanning
bash/zsh shell history specifically. `shellhistleak` differs in scope and
detail: it also parses fish's YAML-like `fish_history` format explicitly
(not just bash/zsh), targets the exact five command-line idioms listed
above with named, documented detectors, redacts every secret in its own
output (never printing the full captured value), and ships a documented
JSON output mode and `--strict` opt-in tier. See [DETAILS.md](DETAILS.md)
for the full, honest comparison.

## Install

```sh
go install github.com/jay-tank/shellhistleak@latest
```

Or build from source:

```sh
CGO_ENABLED=0 go build -o shellhistleak .
```

## Usage

```sh
shellhistleak scan [file...] [--json] [--strict] [--format=bash|zsh|fish]
```

With no files given, it scans whichever of the current user's default
history files exist: `~/.bash_history`, `~/.zsh_history`,
`~/.local/share/fish/fish_history`.

```sh
$ shellhistleak scan ~/.bash_history
[SH001] BLOCKER: /home/jay/.bash_history:842: Authorization/API-key header (redacted: ******************************7890)
[SH002] WARNING: /home/jay/.bash_history:901: secret-named variable assignment (redacted: ***************************90AB)

2 finding(s)
```

The secret value itself is **always redacted** in output (text and JSON):
only the detector type and the last 4 characters are ever shown, never the
full value — see [DETAILS.md](DETAILS.md) for the redaction policy.

Exit codes: `0` clean, `1` at least one blocker (`SH001`, or `SH002` under
`--strict`), `2` usage error (no history file found, unreadable, bad flag).

See [docs/USAGE.md](docs/USAGE.md) for full flag documentation and
remediation guidance, and [DETAILS.md](DETAILS.md) for exactly how each
detector works and its documented false-positive/negative limits.

## License

MIT, see [LICENSE](LICENSE).
