# Usage

## `analyzePackage(options)`

```ts
import { analyzePackage } from "dualguard";

const result = analyzePackage({
  packageDir: "/path/to/node_modules/some-lib",
});

result.packageName; // string | null
result.findings;    // Finding[]
```

Each `Finding` has:

```ts
{
  kind: "split-entry-singleton-state" | "duplicate-install" | "self-referencing-exports";
  packageName: string;
  message: string;
  detail: Record<string, unknown>;
  severity: "warning" | "error";
}
```

## `scanNodeModules(options)`

```ts
import { scanNodeModules } from "dualguard";

const result = scanNodeModules({
  rootDir: process.cwd(),
  only: ["lodash", "some-lib"], // optional: limit which package names to check
});

result.packagesScanned; // number of distinct package names found
result.findings;        // Finding[] (duplicate-install + nested split-entry findings)
```

## `findModuleScopeSingletonPatterns(source)`

Lower-level helper used internally — scans raw source text for module-scope
singleton/shared-state patterns. Useful if you want to run the heuristic
against source you've already loaded another way.

```ts
import { findModuleScopeSingletonPatterns } from "dualguard";

findModuleScopeSingletonPatterns(`const cache = new Map();`);
// [{ pattern: "new Map() at module scope", line: 1, snippet: "const cache = new Map();" }]
```

## CLI

```bash
npx dualguard [rootDir]
```

Scans `rootDir` (default: current directory) with `scanNodeModules` and
prints findings. Exits with code `1` if any `error`-severity finding is
present, `0` otherwise — suitable for CI.

## Recommended CI usage

Run `npx dualguard .` as a postinstall or CI step in any package that ships
dual ESM/CJS builds via `tsup`, `unbuild`, or hand-written `exports` maps,
to catch newly introduced singleton state before it ships as a
dual-package-hazard-prone release.
