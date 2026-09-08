# Packages Workspace — Documentation Index

This `docs/` folder is the single home for all Markdown documentation in this
workspace. Going forward, every new project-related `.md` file gets created
here, not scattered at the repo root or inside scratch locations.

## Contents

- [progress.md](progress.md) — **single source of truth** for the full
  package inventory: every package on disk across all 7 languages, its
  status (built-only / pushed / fully published), registry link, and
  counts. Other docs link here rather than repeating exact numbers.
- [ENVIRONMENT_SETUP.md](ENVIRONMENT_SETUP.md) — step-by-step guide to
  reproduce the full 7-language toolchain (Go, Node/nvm, Rust/rustup,
  Java+Maven, PHP, Ruby) and the local git identity, on a fresh machine
  with no root/sudo.
- [CREDENTIALS.md](CREDENTIALS.md) — what accounts/tokens a fresh machine
  needs per registry (GitHub, PyPI, npm, Go modules, Packagist, crates.io,
  Sonatype/Maven Central), and the env-var-at-invocation-time-only pattern
  used to supply them — nothing is ever stored in a file.
- [package-push-and-publish.md](package-push-and-publish.md) — the full,
  repeatable process for pushing a package to GitHub and publishing it to
  its registry (PyPI/npm/Go modules/Packagist/crates.io/Maven Central),
  including account rules, the push-script pattern, and the project-local
  GPG/Maven-settings recipe for Java packages.
- [trend-themes.md](trend-themes.md) — current high-growth tech themes
  (Agentic AI, LLMOps, Platform Engineering, FinOps, Cloud/K8s Security,
  etc.) to draw new package ideas from — every idea still goes through the
  normal dedup/gap-check pipeline before being built.
- [claude-conversation.md](claude-conversation.md) — running backup/history of
  Claude Code conversations and decisions made in this workspace.
- `superpowers/specs/` — one design spec per package
  (`YYYY-MM-DD-<package>-design.md`).
- `superpowers/plans/` — one implementation plan per package
  (`YYYY-MM-DD-<package>-implementation.md`).

## Convention

- New docs go in `docs/`, named descriptively in kebab-case
  (e.g. `docs/tenantlatch-design-notes.md`).
- Packages are organized by language under this workspace:
  `packages/python/<package>/`, `packages/go/<package>/`,
  `packages/node/<package>/`, etc. Each individual package keeps its own
  README/DETAILS/USAGE inside its own folder, per normal package convention —
  this top-level `docs/` is for workspace-wide planning and history, not
  package-user-facing docs.
- The **published** GitHub repo for a package is a separate, standalone git
  history (its root = the package itself, not nested under `python/` etc.) —
  see package-push-and-publish.md for how that's extracted.
- `docs/claude-conversation.md` and any other internal planning notes stay at
  the workspace root and are **never** copied into a package folder that gets
  published — published repos stay Jay-authored only, per standing project
  rules.
