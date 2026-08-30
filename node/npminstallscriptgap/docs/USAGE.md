# Usage

## CLI

```
npminstallscriptgap <project-dir> [--deny-list <file>] [--json] [--strict]
```

### Arguments

- `<project-dir>` — path to the project to scan. Must contain both a
  `package.json` and a `node_modules/` directory (i.e. `npm install` has
  already been run there).

### Options

- `--deny-list <file>` — path to a text file listing package names, one per
  line (`#`-prefixed lines and blank lines are ignored). Any listed package
  found with a `preinstall`/`install`/`postinstall` script always causes the
  process to exit 1, regardless of `--strict`. No deny list ships by
  default — see [DETAILS.md](../DETAILS.md) for why.
- `--json` — emit machine-readable JSON instead of the grouped text report.
- `--strict` — exit 1 if any IS001 or IS002 finding exists (see rules below).
  Without `--strict`, findings are reported but the process still exits 0
  (unless a deny-listed package was found).
- `--help`, `-h` — print help text.

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Report-only mode (default) and no deny-listed package was found |
| 1 | A deny-listed package was found, or `--strict` was passed and at least one IS001/IS002 finding exists |
| 2 | Usage error: project directory not found, no `node_modules/` present, or the `--deny-list` file could not be read |

### Findings

- **IS001** (warning) — a *transitive* dependency (not listed in the root
  `package.json`'s own `dependencies`/`devDependencies`/`optionalDependencies`/
  `peerDependencies`) declares an install script.
- **IS002** (warning) — a *direct* dependency declares an install script.
- **DENYLISTED** (error) — a package on the `--deny-list` was found with an
  install script. Always causes exit 1.

### Example: CI gate that only hard-fails on a known-bad list

```bash
npm install
npx npminstallscriptgap . --deny-list ./install-script-denylist.txt
```

This exits 0 for ordinary native-addon packages and anything else not on
your list, and exits 1 only if a package you've explicitly banned shows up
with an install script — a low-noise gate you can drop into CI immediately.

### Example: strict mode for a locked-down project

```bash
npx npminstallscriptgap . --strict
```

Exits 1 if *any* dependency — direct or transitive — has an install script.
Expect this to require an allowlist workflow in practice (rebuilding
`node-gyp`-based packages without their install scripts running is not
generally possible), so most projects will prefer `--deny-list` or
report-only mode with manual review.

## Programmatic API

```ts
import { scan, formatText, formatJson } from "npminstallscriptgap";

const result = scan({ projectDir: "/path/to/project", denyList: ["evil-pkg"] });

console.log(formatText(result));
// or
console.log(formatJson(result));

// result.entries: InstallScriptEntry[]      — every install-script hit found
// result.findings: Finding[]                — IS001 / IS002 / DENYLISTED findings
// result.directCount / result.transitiveCount
// result.packagesScanned                    — total packages inspected
```

`scan()` throws `UsageError` (also exported) if the project directory or its
`node_modules/` cannot be found.
