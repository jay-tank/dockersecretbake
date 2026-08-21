# Usage

## CLI

```bash
npx orphanexport <entry-point-file> [--readme <path>] [--docs-dir <dir>] [--json] [--strict]
```

### Basic check

```bash
npx orphanexport src/index.ts
```

Given the bundled example fixture at `examples/fixtures/leaky/`:

```ts
// index.ts
export function parseConfig(path: string): Record<string, unknown> { ... }
export function buildInternalRequest(url: string): { url: string } { ... }
export interface QueueItem { id: string; }
export const DEFAULT_RETRIES = 3;
```

```md
<!-- README.md -->
`parseConfig` reads a config file. A `QueueItem` describes one queue entry.
```

Running:

```bash
npx orphanexport examples/fixtures/leaky/index.ts
```

produces:

```
orphanexport: checked 4 export(s) from examples/fixtures/leaky/index.ts
  docs scanned: examples/fixtures/leaky/README.md

Undocumented exports (2):
  OE001 [function] "buildInternalRequest" — line 7 — not found in scanned docs
  OE001 [const] "DEFAULT_RETRIES" — line 17 — not found in scanned docs
```

Exit code is `0` here — OE001 is a non-blocking warning by default.

### Enforcing full coverage in CI

```bash
npx orphanexport src/index.ts --strict
```

Exits `1` if any export is undocumented, `0` otherwise. Wire this into a
CI job the same way you would `tsc --noEmit` or a linter:

```yaml
- name: Check for undocumented exports
  run: npx orphanexport src/index.ts --strict
```

### JSON output

```bash
npx orphanexport src/index.ts --json
```

```json
{
  "entryFile": "/abs/path/src/index.ts",
  "docSources": ["/abs/path/README.md"],
  "exportsChecked": 4,
  "findings": [
    {
      "rule": "OE001",
      "severity": "warning",
      "name": "buildInternalRequest",
      "kind": "function",
      "line": 7,
      "file": "/abs/path/src/index.ts",
      "message": "Exported function \"buildInternalRequest\" (line 7) is not mentioned in any scanned documentation source."
    }
  ]
}
```

### Custom README path

If your package's public docs live somewhere other than the standard
`README.md` next to `package.json`:

```bash
npx orphanexport src/index.ts --readme docs/api-reference.md
```

### Scanning a docs folder

To also scan every markdown file under a `docs/` directory (recursively):

```bash
npx orphanexport src/index.ts --docs-dir docs
```

`--docs-dir` is additive: README.md (or the `--readme` override) is still
scanned, and every `.md` file found under the given directory is scanned
as well.

## Library (programmatic) usage

```ts
import { analyze } from "orphanexport";

const result = analyze({
  entryFile: "src/index.ts",
  // readmePath: "docs/api.md",  // optional override
  // docsDir: "docs",            // optional additional scan directory
});

console.log(`Checked ${result.exportsChecked} export(s)`);
for (const finding of result.findings) {
  console.log(`${finding.rule}: ${finding.name} (line ${finding.line})`);
}
```

Lower-level pieces are also exported for custom tooling:

```ts
import { scanEntryPointExports, isDocumented, loadDocSources } from "orphanexport";

const symbols = scanEntryPointExports("src/index.ts");
const docs = loadDocSources({ entryFile: "src/index.ts" });
const documented = isDocumented("myExport", docs.text);
```

See [README.md](../README.md) for the full flag reference and
[DETAILS.md](../DETAILS.md) for the exact documentation-matching rule and
its documented limitations.
