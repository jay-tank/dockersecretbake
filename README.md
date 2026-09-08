# packages/ — Installable Open-Source Registry Packages

This workspace is Jay Tank's collection of small, genuinely gap-filling,
**installable** open-source packages — published to real language
registries (PyPI, npm, Go modules, Packagist, crates.io, Maven Central) —
built as public portfolio work across 7 languages: Python, Go, Node.js/
TypeScript, Ruby, Java, PHP, Rust.

## Portfolio strategy (hard rule)

Every package here is **original, independently designed, static-analysis
or lint-style CLI tooling that fills a real, verified gap** — not a
repackaging of anything else. In particular:

- **Never repackage the existing ~148-utility reference catalog.** Jay
  maintains a separate `utility/` workspace of small CLI static-analysis
  utilities as clonable GitHub reference repos. Those are explicitly
  **not** turned into installable packages here — doing so would let
  people skip visiting the reference profile entirely, defeating its
  purpose. `packages/` and `utility/` are hard-isolated from each other.
- Every new package idea is checked for **prior art** (is this space
  already crowded by an existing tool/SaaS?) and for **name uniqueness**
  against both the target registry and the existing utility catalog
  before any code is written. See `docs/progress.md`'s "Abandoned/rejected
  candidates" section for examples of ideas killed at this stage.
- Authorship is **`jay-tank` only** — GitHub account, npm/PyPI/crates.io/
  Packagist/Maven accounts, and every commit author. A separate
  `jay-speed` account (Jay's employer's account) is never used from this
  workspace, for anything, ever.
- **Names must be distinctive, not a description with a generic suffix
  bolted on.** Early on, packages drifted into defaulting to a "-gap"
  suffix (`sigverifygap`, `layerleakgap`, ...) until 26 of them ended in
  it — fixed on 2026-09-08 by renaming the 21 that were still unpushed to
  real names (`signfence`, `argbake`, ...; see `docs/claude-conversation.md`
  for the full mapping). New packages should read as a name on their own,
  the way `ragmoat`, `spanhawk`, `dockersecretbake`, and `mcpwary` already
  do — verified for GitHub/registry name availability and catalog
  collisions the same as any other naming step.

## Folder structure

```
packages/
  python/<package>/   — src-layout, hatchling, pyproject.toml
  go/<package>/        — flat package main, go.mod
  node/<package>/      — tsup dual ESM+CJS build
  ruby/<package>/      — installable gems
  java/<package>/      — Maven packages
  php/<package>/       — Composer packages
  rust/<package>/      — Cargo crates
  docs/                — workspace-wide planning docs (this file's companions)
  repos/               — GITIGNORED — standalone extracted git repos, one per
                          pushed/pushable package, each with independent history
  scripts/             — GITIGNORED — one push-<name>.sh per package
```

Each individual package (every language) follows the same internal
convention: `README.md`, `DETAILS.md` (the honest "why does this gap exist"
writeup with prior-art comparisons), `docs/USAGE.md`, `examples/`, tests,
`LICENSE` (MIT, Copyright (c) 2026 Jay), `.github/workflows/ci.yml`.

`repos/` and `scripts/` are gitignored and **local-only** — they don't ship
in the mirrored/cloned repo. That's expected: they're regenerated on demand
per package right before a push (see `docs/package-push-and-publish.md`),
not permanent artifacts.

## Where to look next

- **`docs/progress.md`** — the single source of truth for the full package
  inventory: every package on disk, its language, a one-line description,
  and its current status (published / pushed-only / built-only). Always
  check here for exact counts — they are intentionally not repeated
  elsewhere to avoid drift.
- **`docs/ENVIRONMENT_SETUP.md`** — reproduce the exact 7-language
  toolchain environment (and local git identity) on a fresh machine with
  no root/sudo assumed. Start here if you're setting this workspace up
  somewhere new.
- **`docs/CREDENTIALS.md`** — what accounts/tokens a fresh machine needs
  per registry, and the exact never-touches-disk pattern used to pass them
  to push/publish scripts.
- **`docs/trend-themes.md`** — the current theme list (Agentic AI, LLMOps,
  Platform Engineering, FinOps, Cloud/K8s Security, etc.) to draw new
  package ideas from, so the portfolio stays aligned with current industry
  direction rather than only classic DevOps.
- **`docs/package-push-and-publish.md`** — the full, repeatable process
  for taking a package from this workspace to a public GitHub repo and
  its registry, including the Maven Central / GPG signing recipe.
- **`docs/README.md`** — index of every doc in `docs/`.
- **`docs/claude-conversation.md`** — running history of decisions made in
  this workspace.

## Quick start (fresh machine)

1. Clone this repo.
2. Follow `docs/ENVIRONMENT_SETUP.md` end to end (toolchains + local git
   identity — a plain `git clone` does **not** carry local git config).
3. Read `docs/progress.md` to see what's already built/published.
4. If you intend to push or publish a package, read `docs/CREDENTIALS.md`
   first — this repo intentionally has zero embedded credentials, and
   getting a fresh account/token set up per registry is a manual,
   per-machine step.
