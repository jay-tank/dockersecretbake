# Environment Setup — Reproducing This Workspace on a Fresh Machine

This is a step-by-step guide to reproduce the exact toolchain environment
used to build and publish everything in `packages/`, on a brand-new
machine, **assuming no root/sudo access**. Every tool below is installed
user-space (`~/.local/...` or a per-tool manager), which is what makes this
possible without admin rights.

Versions below were verified live in the working environment on
**2026-09-07** — re-run the "verify" command for each tool after install to
confirm you got something at least this recent (always prefer the latest
secure, non-deprecated release over pinning to exactly these numbers).

## 0. Clone the repo

```bash
git clone <this-repo-url> packages
cd packages
```

## 1. Local git identity (do this FIRST, before any commit)

**This is the single most important step and the easiest to forget** — a
`git clone` does not carry another machine's *local* git config, only
what's committed in tracked files. This workspace intentionally uses a
**local** (not global) git identity, because Jay's global git identity
(`jay-speed` / `jay.tank@tryspeed.com`) is different and used for unrelated
employer work. Every repo under `revamp/` (this one included) needs this
local override re-applied by hand on a fresh clone:

```bash
git config user.name "jay-tank"
git config user.email "97581014+jay-tank@users.noreply.github.com"
```

Verify:
```bash
git config user.name    # must print: jay-tank
git config user.email   # must print: 97581014+jay-tank@users.noreply.github.com
```

(These two lines are simple enough to inline directly rather than wrap in a
script — there's no branching logic and nothing to get wrong.)

**Hard rule:** the GitHub account for all push/publish operations from this
workspace is `jay-tank` ONLY. A separate `jay-speed` account (Jay's
employer's account) must never be used here, no exceptions.

## 2. Go

Install to user space (no package manager needed):

```bash
mkdir -p ~/.local
curl -fsSL https://go.dev/dl/go1.23.4.linux-amd64.tar.gz | tar -C ~/.local -xz
# check https://go.dev/dl/ for the current latest stable release/arch before running this
```

Add to your shell profile (`~/.bashrc` / `~/.zshrc`):
```bash
export PATH="$PATH:$HOME/.local/go/bin"
export PATH="$PATH:$(go env GOPATH)/bin"   # for installed Go tools, once go is on PATH
```

Verify: `go version` → verified `go1.23.4 linux/amd64` in this environment.

## 3. Node.js (via nvm)

```bash
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.1/install.sh | bash
# check https://github.com/nvm-sh/nvm/releases for the current nvm release tag
```

Add to your shell profile:
```bash
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
```

Install and select the LTS release:
```bash
nvm install --lts
nvm use --lts
```

Verify: `node --version` → verified `v20.19.5` in this environment (nvm's
current LTS line at time of writing); `npm --version` → verified `10.8.2`.

## 4. Rust (via rustup)

```bash
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
```

This installs to the standard `~/.cargo` / `~/.rustup` (user-space by
default, no root needed) and the installer offers to add
`$HOME/.cargo/bin` to your PATH itself — accept that, or add manually:
```bash
export PATH="$PATH:$HOME/.cargo/bin"
```

Verify: `rustc --version` → verified `rustc 1.97.1` in this environment.

## 5. Java (Temurin JDK) + Maven

Download a Temurin JDK build (no root needed, just extract):
```bash
mkdir -p ~/.local
# fetch the current Temurin LTS build for your arch from https://adoptium.net/
# extracted here as: ~/.local/jdk25  (verified: Temurin-25.0.4+7, JDK 25 LTS)
```

Download Maven similarly (binary tarball, extract to `~/.local/maven`):
```bash
# fetch from https://maven.apache.org/download.cgi
# extracted here as: ~/.local/maven  (verified: Apache Maven 3.9.16)
```

Add to your shell profile:
```bash
export JAVA_HOME="$HOME/.local/jdk25"
export PATH="$PATH:$JAVA_HOME/bin:$HOME/.local/maven/bin"
```

Verify: `java -version` → verified `openjdk 25.0.4` (Temurin); `mvn -version`
→ verified `Apache Maven 3.9.16`, correctly reporting `Java version: 25.0.4`
and `Maven home: /home/jay/.local/maven`.

For Maven Central publishing (the `java/scopeward` package specifically),
see the dedicated GPG/Maven-credentials section in
`docs/package-push-and-publish.md` — it uses a **project-local** GPG
keyring and Maven `settings.xml`, not `~/.gnupg` or `~/.m2/settings.xml`.

## 6. PHP

Download a prebuilt PHP 8.x static/portable binary build for your distro
(no root needed — extract to `~/.local/php85`):
```bash
# verified working here: PHP 8.5.9 (cli), Ubuntu 22.04 (jammy) prebuilt binary
# NOTE: a build targeting a newer Ubuntu (e.g. 24.04/noble) will fail with a
# glibc version mismatch on an older Ubuntu 22.04 (jammy) system — match the
# prebuilt binary's target distro to your actual OS, or build from source.
```

Add to your shell profile:
```bash
export PATH="$PATH:$HOME/.local/php85/usr/bin"
```

Required extensions must be enabled in
`~/.local/php85/usr/bin/php.ini` (or wherever that build's `php.ini`
lives — check `php --ini` for the loaded path):
```ini
extension=phar
extension=mbstring
extension=iconv
extension=ctype
extension=tokenizer
extension=dom
extension=xml
extension=simplexml
extension=xmlreader
extension=xmlwriter
```
These are needed for Composer and the PHP packages' test suites
(`php/idorguard`, `php/sessionlock`) to run.

Install Composer (also user-space, no root):
```bash
php -r "copy('https://getcomposer.org/installer', 'composer-setup.php');"
php composer-setup.php --install-dir=$HOME/.local/bin --filename=composer
php -r "unlink('composer-setup.php');"
export PATH="$PATH:$HOME/.local/bin"
```

Verify: `php --version` → verified `PHP 8.5.9 (cli) (NTS)`.

## 7. Ruby

This workspace uses the **system Ruby** (no rbenv/rvm layer), with gems
installed to the user's local gem path rather than a system location:

```bash
gem install bundler --user-install
```

Add to your shell profile:
```bash
export PATH="$PATH:$HOME/.local/share/gem/ruby/3.0.0/bin"
```

Adjust the `3.0.0` segment to match your system Ruby's actual ABI version —
check with `ruby -e 'puts RbConfig::CONFIG["ruby_version"]'`.

Verify: `ruby --version` → verified `ruby 3.0.2p107` (Ubuntu 22.04 system
Ruby) in this environment; `gem env gemdir` confirms the base gem dir.

## 8. Full PATH block (copy-paste into `~/.bashrc` or `~/.zshrc`)

```bash
# --- packages/ workspace toolchains ---
export PATH="$PATH:$HOME/.local/go/bin"
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
export PATH="$PATH:$HOME/.cargo/bin"
export JAVA_HOME="$HOME/.local/jdk25"
export PATH="$PATH:$JAVA_HOME/bin:$HOME/.local/maven/bin"
export PATH="$PATH:$HOME/.local/php85/usr/bin:$HOME/.local/bin"
export PATH="$PATH:$HOME/.local/share/gem/ruby/3.0.0/bin"
```

Then in each new shell (nvm doesn't auto-select a Node version):
```bash
nvm use --lts
```

## 9. Verify everything at once

```bash
go version
node --version && npm --version
rustc --version
java -version && mvn -version
php --version
ruby --version
git config user.name && git config user.email   # must show jay-tank identity
```

## 10. GitHub CLI (`gh`), for push scripts

```bash
# install per https://github.com/cli/cli#installation (a prebuilt binary
# tarball works user-space too, extract and add its bin/ to PATH)
gh auth login
gh api user   # MUST resolve to "jay-tank" before running any push script
```

Every push script in `scripts/` (gitignored, regenerated per package —
see `docs/package-push-and-publish.md`) checks this before doing anything,
but verify it yourself too before running one by hand.

## What this does NOT cover

- **No Docker/containers are used anywhere in this workspace.** Nothing
  here needs a container runtime.
- **No Terraform state belongs to this workspace itself** — some packages
  (e.g. `lockvet`, `tfplanstale`) analyze *other people's*
  Terraform files as their test fixtures, but this workspace has no
  Terraform of its own to apply.
- **No cron jobs or scheduled tasks** are used by this workspace.
- Credentials/tokens (GitHub PAT, PyPI/npm tokens, Sonatype/GPG, etc.) are
  explicitly **not** covered here — see `docs/CREDENTIALS.md`.
