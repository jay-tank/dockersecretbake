# orphanexport

Static CLI that flags a named export from a TypeScript/JavaScript package's
**public entry point** that is never mentioned anywhere in that package's
**README.md** (or, optionally, its `docs/` folder) — undocumented public
API surface, as a CI gate.

A library exports a function/class/type that works fine and has no bugs,
but no user will ever discover it exists because it's not in any doc.
That's wasted API surface, and a common source of "wait, this library
could already do that?" surprise. `orphanexport` cross-references a
package's *actual exported symbols* against its own hand-written
documentation *text* — a check that existing documentation generators
(TypeDoc, API Extractor) do not perform. See [DETAILS.md](./DETAILS.md)
for the full gap analysis.

## Install

```bash
npm install --save-dev orphanexport
```

## Usage

```bash
npx orphanexport src/index.ts
npx orphanexport src/index.ts --json
npx orphanexport src/index.ts --strict
npx orphanexport src/index.ts --readme docs/api.md
npx orphanexport src/index.ts --docs-dir docs
```

Example output:

```
orphanexport: checked 4 export(s) from src/index.ts
  docs scanned: README.md

Undocumented exports (2):
  OE001 [function] "buildInternalRequest" — line 7 — not found in scanned docs
  OE001 [const] "DEFAULT_RETRIES" — line 17 — not found in scanned docs
```

## What it checks

For the given entry point file, `orphanexport` (via
[ts-morph](https://ts-morph.com/)) enumerates:

- top-level `export function`, `export class`, `export interface`,
  `export type`, `export const`/`let`/`var`, `export enum` declarations
- `export { a, b }` re-export lists
- the default export, recorded by its declared identifier name when one
  exists (`export default function myThing() {}` → `myThing`); a fully
  anonymous default export (`export default class {}`) is recorded under
  the literal name `"default"`, since there is no identifier to search for

Each exported symbol's name is then checked against the text of
`README.md` (by default) or `docs/api.md` / any path given via
`--readme`, plus every `.md` file recursively under `--docs-dir` when
passed. A symbol counts as **documented** if:

- its name appears anywhere inside a fenced code block or inline code
  span, as a plain substring, OR
- its name appears anywhere in the full text bounded on both sides by a
  non-alphanumeric/non-`_`/non-`$` character (a "whole word" match)

Anything else is flagged as **OE001**.

This is a deliberately honest, purely textual/substring rule — not
semantic or NLP-based matching. See [DETAILS.md](./DETAILS.md) for its
documented false-positive and false-negative cases.

## Findings

| Rule  | Severity | Meaning                                                        |
| ----- | -------- | --------------------------------------------------------------- |
| OE001 | warning  | An exported symbol from the entry point has zero matches in docs |

OE001 is a warning, not a blocker, by default: an undocumented export is a
coverage gap, not a bug. Pass `--strict` to make its presence fail the run
(exit code 1) — useful as a CI gate once you want to enforce full README
coverage.

## Exit codes

- `0` — clean, or findings exist but `--strict` was not passed
- `1` — OE001 findings exist and `--strict` was passed
- `2` — usage error (entry point file not found, or not parseable)

## Options

| Flag              | Description                                                            |
| ----------------- | ------------------------------------------------------------------------ |
| `--readme <path>` | README/markdown file to scan. Defaults to `README.md` in the entry point's nearest package root. |
| `--docs-dir <dir>` | Also scan every `.md` file recursively under this directory.          |
| `--json`          | Emit findings as JSON instead of human-readable text.                  |
| `--strict`        | Exit `1` if any OE001 finding exists.                                   |
| `--help`, `-h`    | Show usage text.                                                        |

See [docs/USAGE.md](./docs/USAGE.md) for a walkthrough with real fixture
output and library (programmatic) usage.

## License

MIT © 2026 Jay
