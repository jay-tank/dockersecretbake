# Packages Workspace — Documentation Index

This `docs/` folder is the single home for all Markdown documentation in this
workspace. Going forward, every new project-related `.md` file gets created
here, not scattered at the repo root or inside scratch locations.

## Contents

- [claude-conversation.md](claude-conversation.md) — running backup/history of
  Claude Code conversations and decisions made in this workspace.
- [progress.md](progress.md) — status log of packages under design/build here,
  and the `packages/<language>/<package>/` folder convention.
- [package-push-and-publish.md](package-push-and-publish.md) — the full,
  repeatable process for pushing a package to GitHub and publishing it to its
  registry (PyPI/npm/Go modules), including account rules and script pattern.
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
