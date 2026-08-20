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

## Registries reference

| Ecosystem | Registry | Account needed | Upload tool |
|---|---|---|---|
| Python | [pypi.org](https://pypi.org) (+ [test.pypi.org](https://test.pypi.org) for dry runs) | PyPI account + API token | `twine` |
| Node.js | [npmjs.com](https://www.npmjs.com) | npm account + auth token | `npm publish` |
| Go | [pkg.go.dev](https://pkg.go.dev) (proxied automatically from the module's git tags — no separate upload step) | none beyond GitHub | `git tag` + `go list -m` to trigger indexing |
| GitHub (all) | [github.com](https://github.com) | `jay-tank` account, PAT with repo scope | `gh` CLI |
