# Design notes

## The problem

Node.js supports packages that ship both a CommonJS and an ESM build, wired
up via the `exports` map's `require`/`import` conditions. If the same
package ends up loaded through *both* conditions in one process — which
happens routinely in mixed-module-system dependency graphs — Node treats
them as two entirely separate modules with two separate top-level scopes.
Any state a package intends to be a shared singleton (a cache, a registry,
a class used in `instanceof` checks) silently becomes two independent
copies. This is Node's documented "dual package hazard."

The realistic trigger isn't usually "my own code imports both forms" — it's
transitive: package A `require()`s a dependency, package B `import()`s the
same dependency, and if that dependency is *also* duplicated on disk (two
different installed versions satisfying two different semver ranges), A and
B don't even get the same file's two entry points — they get two entirely
distinct install directories.

## Why not covered elsewhere

- Node's own docs describe the hazard but ship no tooling to detect it.
- Bundlers (tsup, unbuild, rollup) verify their own dual output builds
  transpile correctly, not whether the *result* is safe to double-load.
- Lint rules and `publint`/`are-the-types-wrong` check `exports` map
  *correctness* (do the paths resolve, do types match) but not whether the
  two resolved files share mutable state.

## Detection design

### `analyzePackage` (static, per-package)

1. Parse `package.json`, resolve the `exports["."]` conditions for
   `require` and `import`.
2. If they point at different physical files, read both and run a
   heuristic module-scope scan (`findModuleScopeSingletonPatterns`) for:
   - `new Map()` / `new WeakMap()` / `new Set()` at top-level scope
   - bare `Symbol(...)` (excluding `Symbol.for(...)`, which is
     process-wide-registry-safe by design)
   - module-level mutable object/array literals (`let`/`var` at top scope)
   - `globalThis.__*` cache assignments
3. Brace-depth tracking excludes matches nested inside function/class
   bodies (local state is not a hazard).

This is a heuristic, not a full parser — pathological formatting (e.g.
patterns split across many lines, computed member expressions) can produce
false negatives. It intentionally never produces false positives for the
common "just exports pure functions" case, which is the overwhelming
majority of npm packages, so the signal-to-noise ratio stays high.

### `scanNodeModules` (realized-hazard scan across a project)

Walks `node_modules` recursively (including nested `node_modules` created
by npm/pnpm for conflicting version ranges), groups installs by package
name, and flags any package that is (a) installed more than once on disk
and (b) declares dual require/import entries pointing at different files.
Each install found this way is also run through `analyzePackage`, so a
`duplicate-install` finding is frequently paired with one or more
`split-entry-singleton-state` findings pinpointing exactly which files are
at risk.

## Known limitations (v0.1)

- The singleton-state heuristic is regex/brace-based, not an AST parser —
  it will miss dynamically constructed singletons (e.g. state built inside
  an IIFE or behind a conditional) and could theoretically flag harmless
  module-scope constants that are never mutated (a `new Map()` used as a
  read-only lookup table poses no hazard, but is still flagged since
  distinguishing "read-only" from "written to elsewhere in the file"
  reliably requires real data-flow analysis).
- `scanNodeModules` does not resolve which specific dependents reach a
  duplicated package via `require` vs `import` — it flags *exposure*
  (duplicate install + dual entries), not a proven runtime double-load.
  Proving the latter requires tracing the actual module graph at runtime,
  which is out of scope for a static v0.1.
- Workspace symlinks (npm/pnpm/yarn workspaces linking a local package into
  `node_modules`) are treated as directories like any other install; a
  symlinked workspace package appearing alongside a separately installed
  copy from the registry will correctly show up as a duplicate install.
