# Credentials & Token Workflow

**This repo contains zero embedded credentials, and that's by design, not
an oversight.** Every account/token below is a manual, per-machine setup
step — none of it can be "reproduced" by cloning the repo, and none of it
should ever be added to a file the repo tracks.

## What a fresh machine needs, per registry

| Registry | Account | Credential | Used for |
|---|---|---|---|
| GitHub | `jay-tank` (hard rule — never `jay-speed`) | Personal Access Token (PAT), repo scope | Creating/pushing standalone package repos, `gh repo edit` for topics/description/homepage |
| PyPI | PyPI account (`pypi.org/account/register`) | API token (scoped to a project once it exists, "entire account" for a first publish) | `twine upload` |
| npm | npm account (2FA required) | Granular Access Token, Read+Write, "All packages" | `npm publish` |
| Go modules | none | none | Go modules need no account/token — `pkg.go.dev`/`proxy.golang.org` work purely off public git tags |
| Packagist | Packagist account (GitHub OAuth login as `jay-tank`, fastest) | none beyond the GitHub login itself | one-time package submission + GitHub webhook; releases after that are just `git tag` |
| crates.io | crates.io account via GitHub OAuth login (as `jay-tank`) | API token (`cargo login`) | `cargo publish` |
| Sonatype Central (Maven) | Sonatype Central account, namespace `io.github.jay-tank` verified | Central Publishing token (username/password pair for `settings.xml`) + a GPG keypair (Central requires all artifacts signed) | `mvn -s settings.xml clean deploy` |

## How each is used — env-var-at-invocation-time ONLY

**No credential is ever written to a file Claude reads, a file this repo
tracks, or left sitting in `.git/config`.** The pattern throughout this
workspace is: pass the secret as a shell environment variable directly on
the command that needs it, for that one invocation, and nothing persists
it afterward.

- **GitHub PAT:**
  ```bash
  GH_TOKEN='<pat>' ./push-<name>.sh
  ```
  This is the exact one-liner pattern for every push script in
  `scripts/`. The script itself (see `docs/package-push-and-publish.md`)
  verifies `gh api user` resolves to `jay-tank` before doing anything, and
  refuses otherwise. It also points `origin` at a token-embedded URL only
  long enough to run `git push`, then resets it back to the clean HTTPS
  URL immediately after via a `trap ... EXIT` — the token never sits
  persisted in `.git/config`.

- **PyPI token:**
  ```bash
  TWINE_USERNAME=__token__ TWINE_PASSWORD='<pypi-token>' python3 -m twine upload dist/*
  ```

- **npm token:** `npm login` is interactive (prompts for 2FA) rather than
  env-var based — nothing is typed into chat either way.

- **crates.io token:**
  ```bash
  cargo login <token>   # interactive prompt also works: cargo login
  ```
  (`cargo login` stores the token in `~/.cargo/credentials.toml` by
  design — that's crates.io's own official mechanism, outside this
  workspace's control, and is a per-machine, home-directory file rather
  than anything in this repo.)

- **Packagist:** no CLI token at all — publishing after the first-time
  webhook setup is just `git tag && git push origin <tag>`.

- **Sonatype Central + GPG (Maven):** see the dedicated recipe in
  `docs/package-push-and-publish.md` (Maven Central section) — credentials
  live in a **project-local**, gitignored `settings.xml` and a
  project-local, gitignored `.gnupg/` directory inside
  `packages/repos/scopeward-repo/` (and any future Java package's repo),
  never in `~/.m2/settings.xml` or `~/.gnupg`.

## What is explicitly NOT in this repo

- No `.env` file anywhere holds a real credential. A repo-wide check found
  exactly three `.env`-named files, all of which are **test fixtures** for
  the `dotenvleak`/`shellhistleak` Go packages' own test suites (sample
  "leaky" files the analyzer is supposed to detect) — not configuration
  for this workspace itself. `dotenvleak/examples/clean-repo/.env.example`
  and the sibling leaky-repo fixtures contain only fake placeholder values
  by design, since they exist to be scanned, not loaded.
- No `~/.pypirc`, `~/.npmrc`, or `~/.m2/settings.xml` is tracked or implied
  by anything in this repo — each is a per-machine file a human sets up
  once, outside version control.
- No API key, PAT, or password value appears anywhere in this workspace's
  tracked files. Every doc that references a credential uses a placeholder
  like `<pat>` or `<pypi-token>`.

## One-shot summary for Jay, per push/publish

Every package push/publish is a single command Jay runs himself, with the
token supplied inline and never handled by Claude:

```bash
GH_TOKEN='<pat>' ./scripts/push-<name>.sh
```

Registry publishes (PyPI/npm/crates.io/Maven) are shown command-by-command
in `docs/package-push-and-publish.md` but are **never executed by Claude**
without Jay's explicit go-ahead on that exact command, since PyPI/npm/
crates.io/Maven Central publishes are irreversible (a version number can
never be reused, even after deletion).

## Manual, non-repeatable-from-files steps

These cannot be reproduced by cloning this repo or following any doc here
— they are account-level state that lives only on the registry's servers:

- **Sonatype Central namespace `io.github.jay-tank` verification** — this
  was a one-time domain/namespace ownership check tied to the specific
  Sonatype account used. On a different Sonatype account (or if this one
  is ever lost), the namespace must be re-verified from scratch before any
  Maven Central publish can happen again.
- **npm 2FA enrollment** and **crates.io GitHub OAuth link** — both are
  per-account state on the registry side, not files.
- **Packagist's GitHub webhook** — configured once per package via the
  "GitHub Hook" button shown right after submission; if the repo is ever
  recreated (e.g. after a force-push history rewrite that somehow drops
  the connection, or a repo delete/recreate), this button needs clicking
  again.
