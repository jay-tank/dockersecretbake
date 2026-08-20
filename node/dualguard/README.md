# dualguard

Detects Node.js **dual-package hazard** risk: cases where `require()` and
`import` for the same package can end up loading two independent module
instances, silently breaking `instanceof` checks, caches, and other shared
state.

This is a well-known, well-documented Node.js footgun (see the
[Node.js dual package hazard docs](https://nodejs.org/api/packages.html#dual-package-hazard)),
but nothing in the npm/TS ecosystem checks for it automatically. Bundlers and
build tools (tsup, unbuild, etc.) happily emit dual ESM/CJS builds without
verifying the two builds are actually safe to load together.

## What it checks (v0.1)

1. **`analyzePackage`** — given a single installed package's directory,
   checks whether its `package.json` `exports` map serves *different physical
   files* for the `require` and `import` conditions, and whether either file
   declares **module-scope singleton/shared state** (`new Map()`,
   `new WeakMap()`, `new Set()`, bare `Symbol()`, module-level mutable
   objects, `globalThis.__*` caches). If both are true, loading the package
   via both loaders in the same process will silently duplicate that state.

2. **`scanNodeModules`** — walks a project's `node_modules` (including
   nested installs from conflicting semver ranges) and flags packages that
   are installed at **more than one on-disk location** while also declaring
   dual require/import entries — the *realized* form of the hazard, where
   different parts of your dependency graph can resolve to different
   physical copies of "the same" package.

## Install

```bash
npm install --save-dev dualguard
```

## Usage

```ts
import { analyzePackage, scanNodeModules } from "dualguard";

// Check one package directory (e.g. node_modules/some-lib)
const result = analyzePackage({ packageDir: "./node_modules/some-lib" });

// Scan an entire project for realized duplicate-install hazards
const scan = scanNodeModules({ rootDir: process.cwd() });
```

CLI:

```bash
npx dualguard .
```

See [docs/USAGE.md](./docs/USAGE.md) for the full API and
[DETAILS.md](./DETAILS.md) for the detection design and known limitations.

## License

MIT © 2026 Jay
