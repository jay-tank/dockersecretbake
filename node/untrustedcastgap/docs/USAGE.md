# untrustedcastgap — Usage

## Command

```bash
untrustedcastgap <file-or-glob...> [--json] [--strict]
```

One or more file paths or glob patterns, relative to the current working
directory or absolute, e.g.:

```bash
untrustedcastgap src/handlers.ts
untrustedcastgap "src/**/*.ts" "src/**/*.tsx"
untrustedcastgap src/routes/*.ts --json --strict
```

## Flags

| Flag | Effect |
| --- | --- |
| `--json` | Emit machine-readable JSON to stdout instead of the human-readable text report. |
| `--strict` | Also exit with code `1` when a file has only UC002 warnings and no UC001 blockers. Without `--strict`, UC002-only results exit `0`. |
| `-h`, `--help` | Print the help text and exit `0`. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No findings, or only UC002 warnings without `--strict`. |
| `1` | At least one UC001 blocker finding, or (with `--strict`) at least one UC002 warning. |
| `2` | Usage error: no files/globs given, an unrecognized flag, or the given patterns matched no files. |

## JSON output shape

```jsonc
{
  "filesAnalyzed": 2,
  "blockerCount": 1,
  "warningCount": 1,
  "findings": [
    {
      "rule": "UC001",
      "severity": "blocker",
      "file": "/abs/path/src/handlers.ts",
      "line": 6,
      "column": 16,
      "sourceKind": "fetch-json",
      "castedType": "User",
      "message": "Untrusted JSON source (res.json()) is cast \"as User\" with no runtime validation ..."
    }
  ]
}
```

`sourceKind` is one of `"fetch-json"`, `"json-parse"`, or `"express-body"`.

## CI integration

Run it as a check step; a UC001 finding fails the build by default:

```yaml
- name: Check for unvalidated casts on untrusted JSON
  run: npx untrustedcastgap "src/**/*.ts"
```

Add `--strict` to also fail CI on UC002 warnings once a codebase is clean of
blockers and you want to hold the line that every validation call is
clearly wired to the cast it's meant to guard:

```yaml
- name: Check for unvalidated casts on untrusted JSON (strict)
  run: npx untrustedcastgap "src/**/*.ts" --strict
```

## Programmatic API

```ts
import { analyzeFiles } from "untrustedcastgap";

const results = analyzeFiles({ patterns: ["src/handlers.ts"], cwd: process.cwd() });
for (const result of results) {
  for (const finding of result.findings) {
    console.log(finding.rule, finding.file, finding.line, finding.message);
  }
}
```

`analyzeSourceFile(sourceFile: ts_morph.SourceFile)` is also exported for
callers that already have a ts-morph `Project`/`SourceFile` (e.g. an
existing lint pipeline) and want to avoid re-parsing.
