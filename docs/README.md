# Packages Workspace — Documentation Index

This `docs/` folder is the single home for all Markdown documentation in this
workspace. Going forward, every new project-related `.md` file gets created
here, not scattered at the repo root or inside scratch locations.

## Contents

- [claude-conversation.md](claude-conversation.md) — running backup/history of
  Claude Code conversations and decisions made in this workspace.
- [progress.md](progress.md) — status log of packages under design/build here.

## Convention

- New docs go in `docs/`, named descriptively in kebab-case
  (e.g. `docs/tenantlatch-design-notes.md`).
- Each individual package we prepare for publishing (e.g. `tenantlatch/`)
  keeps its own README/DETAILS/USAGE inside its own folder, per normal
  package convention — this top-level `docs/` is for workspace-wide planning
  and history, not package-user-facing docs.
- `docs/claude-conversation.md` and any other internal planning notes stay at
  the workspace root and are **never** copied into a package folder that gets
  published — published repos stay Jay-authored only, per standing project
  rules.
