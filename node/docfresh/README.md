# docfresh

[![CI](https://github.com/jay-tank/docfresh/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/docfresh/actions/workflows/ci.yml)
[![npm version](https://img.shields.io/npm/v/docfresh.svg)](https://www.npmjs.com/package/docfresh)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Flags README/docs instructions that reference something no longer in your
codebase — starting with the most common case: a stale `npm run <script>`
command that a new contributor will copy-paste and watch fail.

Docs drift from code silently. A script gets renamed or removed in a
refactor, and the README nobody re-reads keeps telling people to run it.
docfresh is a fast, deterministic check for that specific failure mode.

## Quick start

```bash
npx docfresh
```

Checks `README.md` against `package.json` in the current directory and
exits non-zero if it finds a stale `npm run <script>` reference.

```bash
$ npx docfresh
docfresh: found 1 stale reference(s) in README.md

  README.md:7  Docs reference `npm run deploy`, but "deploy" is not defined in package.json's "scripts".
```

Or use it as a library:

```bash
npm install --save-dev docfresh
```

```typescript
import { checkDocs } from "docfresh";

const violations = checkDocs(readmeContent, packageJsonObject);
```

## What it checks (v0.1)

- **Stale npm scripts** — any `` `npm run <name>` `` reference inside a
  code fence or inline code span in your docs is checked against your
  `package.json`'s `scripts` keys. This is the core, deterministic,
  low-false-positive rule and the primary v0.1 scope.
- **Stale env vars** (opt-in, second rule) — any `SCREAMING_SNAKE_CASE`
  reference in code is checked against a caller-supplied list of valid env
  vars. Off by default since there's no automatic source of truth for
  "valid env vars" the way there is for npm scripts.

Both rules only look at code-formatted text (fenced code blocks and inline
code spans), not plain prose — see [docs/USAGE.md](docs/USAGE.md) for why.

See [DETAILS.md](DETAILS.md) for design rationale and scope boundaries.

## CI usage

```yaml
- name: Check docs freshness
  run: npx docfresh
```

## License

MIT
