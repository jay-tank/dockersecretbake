# Package Push & Publish Process

This documents the end-to-end process for taking a package from this local
workspace to (1) a public GitHub repo and (2) its official package registry
(PyPI for Python, npm for Node, Go module proxy for Go, etc.). Follow this
for every package going forward — don't reinvent it per-package.

## 0. Prerequisites (once per package, before pushing anywhere)

- [ ] Package is fully built, tested, and verified locally (all tests pass,
  package builds into a real sdist/wheel — or npm tarball / Go module — and
  installs cleanly from that build in a fresh environment, not just via
  editable/dev install).
- [ ] Package name verified unique against both the target registry (PyPI/
  npm/pkg.go.dev) **and** Jay's existing ~148 utility repos (see
  [[utilities-vs-packages-separation]] in memory — check
  `utility/general/utility-list.md` and the `utility/github/` listing).
- [ ] README, LICENSE, and package metadata (`pyproject.toml` /
  `package.json` / `go.mod`) are complete — registries reject or badly
  render packages missing these.

## 1. GitHub push

**Account:** always `jay-tank`. **Never `jay-speed`** (Jay's separate
company account) — see the hard rule in memory
([[github-account-restriction]]). Any script/command must verify the
authenticated identity resolves to `jay-tank` before doing anything, and
refuse otherwise.

**Naming:** repo name = package's install name exactly (no `pkg-`/`-lib`
prefix/postfix — see [[github-package-repo-conventions]]).

**Standalone history:** packages live in this workspace as
`packages/<language>/<package-name>/` alongside shared planning docs
(`packages/docs/`) that must never be published. Before pushing, extract
just that package's own commit history into a clean, standalone repo (so
the public repo has package-scoped incremental history, not the whole
workspace mixed in):

```bash
# from the packages/ workspace root, on the package's dev branch
git subtree split --prefix=<language>/<package-name> -b <package-name>-standalone

# then, in a fresh directory outside this workspace:
mkdir -p /home/jay/jay-stack/revamp/<package-name>-repo
cd /home/jay/jay-stack/revamp/<package-name>-repo
git init -q
git pull /home/jay/jay-stack/revamp/packages <package-name>-standalone
git branch -m main
```

**Push steps** (create → push → topics → description), done via a small
idempotent script rather than by hand each time, because:
- The repo may already exist (a prior attempt succeeded partway) — check
  with `gh repo view` before calling `gh repo create`.
- The local `origin` remote may already exist from a prior attempt —
  `set-url` if present, `add` if not.
- A plain `git push` doesn't authenticate with `GH_TOKEN` (that only covers
  `gh` API calls) — point `origin` at a token-embedded URL just long enough
  to push, then reset it back to the clean URL immediately after (via a
  `trap ... EXIT`), so the token never sits persisted in `.git/config`.
- The **PAT itself is never typed into chat or saved to a file Claude can
  read** — pass it as a runtime env var directly to the script:
  `GH_TOKEN='<pat>' ./push-<package-name>.sh`.

See the disputeguard push script pattern (built 2026-08-20) for the
reference implementation of all of the above — ask Claude to regenerate an
equivalent for a new package rather than writing one from scratch.

**Topics + description** (via `gh repo edit --add-topic ... --description
...`): pick 1 registry-type topic (`pypi-package`/`npm-package`/
`go-module`), the language, and 2-4 domain topics. Description gets a `📦 `
prefix to visually flag it as a package (vs a utility) in repo-list views.

## 2. PyPI publish (Python packages)

**This is a one-way action** — once a version number is uploaded to PyPI,
it can never be reused, even if the whole project is deleted. Per standing
project rules, Claude will show every command but never run an actual
`twine upload` without Jay's explicit go-ahead on that specific command.

### Step-by-step

1. **Create a PyPI account** (if you don't have one): https://pypi.org/account/register/
   Also consider **TestPyPI** (https://test.pypi.org/) for a dry run first —
   it's a separate, throwaway instance of the same registry, good for
   catching packaging mistakes before the real, irreversible upload.

2. **Generate an API token** (safer than a username/password — scoped, revocable):
   PyPI account settings → API tokens → "Add API token". Scope it to the
   specific project once the project exists on PyPI (after the first
   upload), or "entire account" for the very first publish of a new project.
   Store it the same way as the GitHub PAT — never in chat, never in a
   file Claude reads. A `~/.pypirc` file (mode 600) or a runtime env var
   (`TWINE_PASSWORD`) both work; env var is preferred for the same
   never-touch-disk reasoning as the GitHub token.

3. **Install the build/upload tooling** (once):
   ```bash
   pip install --upgrade build twine
   ```

4. **Build the distribution** from the package directory
   (`packages/python/<package-name>/`):
   ```bash
   cd packages/python/disputeguard
   rm -rf dist build *.egg-info   # clean slate
   python3 -m build
   ```
   This produces `dist/<package-name>-<version>.tar.gz` (sdist) and
   `dist/<package-name>-<version>-py3-none-any.whl` (wheel).

5. **Sanity-check the build** — install the wheel into a throwaway venv and
   confirm it actually works, before uploading anywhere:
   ```bash
   python3 -m venv /tmp/check-env
   /tmp/check-env/bin/pip install dist/*.whl
   /tmp/check-env/bin/python -c "import disputeguard; print(disputeguard.__version__)"
   rm -rf /tmp/check-env
   ```

6. **Validate the metadata** (catches common rejection causes before upload):
   ```bash
   python3 -m twine check dist/*
   ```

7. **(Recommended first time) Upload to TestPyPI**, confirm it installs from there:
   ```bash
   TWINE_USERNAME=__token__ TWINE_PASSWORD='<testpypi-token>' \
     python3 -m twine upload --repository testpypi dist/*
   pip install --index-url https://test.pypi.org/simple/ disputeguard
   ```

8. **Upload to the real PyPI** — the irreversible step, run only after
   Jay's explicit confirmation of this exact command:
   ```bash
   TWINE_USERNAME=__token__ TWINE_PASSWORD='<pypi-token>' \
     python3 -m twine upload dist/*
   ```

9. **Verify** the live page: `https://pypi.org/project/<package-name>/`,
   and that `pip install <package-name>` actually works from a clean machine
   /venv.

10. **Tag the release in git** (both the workspace repo and the standalone
    package repo), and cut a GitHub Release matching the version:
    ```bash
    git tag v0.1.0
    git push origin v0.1.0
    gh release create v0.1.0 --title "v0.1.0" --notes "Initial release."
    ```

### After the first publish

- Add a PyPI version badge to the package's README
  (`https://img.shields.io/pypi/v/<package-name>.svg`, linking to the PyPI
  project page) — this was left as a placeholder-only badge before the
  first real publish.
- Future releases: bump `version` in `pyproject.toml`, repeat steps 4-10.
  PyPI rejects re-uploading an existing version number outright, so the
  version bump has to happen first.

## 3. npm publish (Node.js packages)

Like PyPI, **this is effectively one-way** — npm allows unpublishing only
within 72 hours of a first publish, and never allows reusing a version
number afterward even if unpublished. Claude will show every command but
never run an actual `npm publish` without Jay's explicit go-ahead, and Jay
runs the actual authenticated command himself per [[push-script-token-workflow]]
(same as the GitHub PAT — tokens are never typed into chat or handled by Claude).

### Account and token setup (once)

1. **Create an npm account**: https://www.npmjs.com/signup. Enable 2FA
   (npm requires it for publishing as of the 2026 security changes).
2. **No organization is required.** An npm org only grants a `@scope/`
   name prefix and team management — it has nothing to do with
   public-vs-private visibility, and org access tokens don't even grant
   package-publish rights. Publish plain, unscoped package names directly
   under the personal account unless a scope is specifically wanted.
3. **Generate a token**: only **Granular Access Tokens** exist now (classic
   tokens were removed Nov 2025) — profile → Access Tokens → Generate New
   Token → Granular Access Token → Read and write → Packages/scopes:
   "All packages" (a brand-new package can't be scoped to itself yet) →
   Organizations: "No access" → set an expiration (required).

### Step-by-step publish

1. **Verify the name is free**: `curl -s -o /dev/null -w '%{http_code}' https://registry.npmjs.org/<name>` → `404` means available.
2. **`cd` into the extracted standalone repo** (`packages/repos/<name>-repo/`) —
   publishing from the wrong directory (e.g. `$HOME`) fails with `ENOENT
   Could not read package.json`.
3. **Install deps and build before publishing** — the standalone repo's
   `dist/` is gitignored (correctly, source of truth is `src/`), so it
   does not exist until built. **This is the single most important
   gotcha**: `npm publish` will happily tar up whatever `files` it finds
   with no error if `dist/` is missing, silently producing a broken
   3-file tarball (just `LICENSE`/`README.md`/`package.json`, no code at
   all) that installs but can't be `require()`d. Always:
   ```bash
   cd packages/repos/<name>-repo
   npm install
   npm run build
   ls dist/   # sanity-check it's actually populated (ESM + CJS + .d.ts)
   ```
4. **Log in** (interactive, prompts for 2FA — nothing typed in chat):
   ```bash
   npm login
   ```
5. **Dry-run first** to inspect exactly what will be published:
   ```bash
   npm publish --access public --dry-run
   ```
   Confirm the "Tarball Contents" list includes `dist/` files, not just
   the 3 root files — that was the exact failure mode caught on
   billing-invariant's first attempt.
6. **Publish for real**:
   ```bash
   npm publish --access public
   ```
7. **Verify end-to-end** — don't trust the "npm notice" success output alone:
   ```bash
   curl -s https://registry.npmjs.org/<name>/<version>   # confirm live on registry
   mkdir -p /tmp/<name>-install-test && cd /tmp/<name>-install-test
   npm init -y && npm install <name>
   node -e "console.log(Object.keys(require('<name>')))"   # confirms it actually works when required
   ```
8. **Tag the release** the same way as PyPI (step 10 above).

### After the first publish

- Add an npm version badge to the package's README
  (`https://img.shields.io/npm/v/<name>.svg`, linking to the npm project page).
- Update the GitHub repo's homepage field to the npm URL if not already
  set by the push script.
- Future releases: bump `version` in `package.json`, repeat steps 2-8.

## 4. Go module publish (Go packages)

The simplest of all three ecosystems — **no registry upload, no account,
no token at all.** `pkg.go.dev` and the module proxy (`proxy.golang.org`)
work purely off git tags on the public GitHub repo.

1. Tag and push the release from the standalone repo:
   ```bash
   cd packages/repos/<name>-repo
   git tag v0.1.0
   git push origin v0.1.0
   ```
2. Trigger the module proxy to fetch and cache it (no auth needed):
   ```bash
   export PATH=$PATH:/home/jay/.local/go/bin
   GOPROXY=https://proxy.golang.org GO111MODULE=on go list -m github.com/jay-tank/<name>@v0.1.0
   ```
3. Confirm the proxy actually has it (this is the part that matters —
   `pkg.go.dev`'s own web page can lag behind the proxy by several
   minutes, so don't treat a 404 on the pkg.go.dev page alone as failure):
   ```bash
   curl -s https://proxy.golang.org/github.com/jay-tank/<name>/@v/list
   ```
4. If `pkg.go.dev/github.com/jay-tank/<name>` still 404s after a few
   minutes, use the "Request '<module>'" button shown on that page — it
   explicitly triggers indexing.
5. Set the GitHub repo's homepage to the pkg.go.dev page:
   ```bash
   gh repo edit jay-tank/<name> --homepage "https://pkg.go.dev/github.com/jay-tank/<name>"
   ```
   (requires `gh auth status` to show `jay-tank` — if it 404s on a repo
   that definitely exists, `gh` is very likely authenticated as the wrong
   account or logged out; check before assuming the repo is broken.)

## 5. Packagist publish (PHP packages)

Requires a free Packagist account (GitHub OAuth login is fastest — no new
password), but no separate token/CLI tool beyond `git tag`.

1. Sign in at https://packagist.org with the `jay-tank` GitHub account.
2. Tag and push the release the same way as Go:
   ```bash
   cd packages/repos/<name>-repo
   git tag v0.1.0
   git push origin v0.1.0
   ```
3. Submit the package at https://packagist.org/packages/submit, pasting
   the GitHub URL (`https://github.com/jay-tank/<name>`) — Packagist reads
   the package name/description/license straight from `composer.json`.
4. Click the one-click "GitHub Hook" button Packagist shows right after
   submission, authorizing it so future tags auto-publish without a
   manual resubmit each release.

## Registries reference

| Ecosystem | Registry | Account needed | Upload tool |
|---|---|---|---|
| Python | [pypi.org](https://pypi.org) (+ [test.pypi.org](https://test.pypi.org) for dry runs) | PyPI account + API token | `twine` |
| Node.js | [npmjs.com](https://www.npmjs.com) | npm account + auth token | `npm publish` |
| Go | [pkg.go.dev](https://pkg.go.dev) (proxied automatically from the module's git tags — no separate upload step) | none beyond GitHub | `git tag` + `go list -m` to trigger indexing |
| PHP | [packagist.org](https://packagist.org) | Packagist account (GitHub OAuth) | `git tag` + one-time package submit + GitHub webhook |
| GitHub (all) | [github.com](https://github.com) | `jay-tank` account, PAT with repo scope | `gh` CLI |
