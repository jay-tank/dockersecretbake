# graphqln1 — Usage

## Command

```bash
graphqln1 <file-or-glob...> [--json] [--strict]
```

One or more file paths or glob patterns, relative to the current working
directory or absolute, e.g.:

```bash
graphqln1 src/resolvers.ts
graphqln1 "src/**/*.ts" "src/**/*.js"
graphqln1 src/resolvers/*.ts --json --strict
```

## Flags

| Flag | Effect |
| --- | --- |
| `--json` | Emit machine-readable JSON to stdout instead of the human-readable text report. |
| `--strict` | Also exit with code `1` when a file has only GN002 warnings and no GN001 blockers. Without `--strict`, GN002-only results exit `0`. |
| `-h`, `--help` | Print the help text and exit `0`. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No findings, or only GN002 warnings without `--strict`. |
| `1` | At least one GN001 blocker finding, or (with `--strict`) at least one GN002 warning. |
| `2` | Usage error: no files/globs given, an unrecognized flag, or the given patterns matched no files. |

## JSON output shape

```jsonc
{
  "filesAnalyzed": 2,
  "blockerCount": 1,
  "warningCount": 1,
  "findings": [
    {
      "rule": "GN001",
      "severity": "blocker",
      "file": "/abs/path/src/resolvers.ts",
      "line": 4,
      "column": 14,
      "typeName": "User",
      "fieldName": "posts",
      "message": "User.posts: resolver calls \"context.db.post.findMany(...)\" using \"parent\"'s own identifier for every parent row, with no DataLoader or batching detected in this resolver or module. ..."
    }
  ]
}
```

## CI integration

Run it as a check step; a GN001 finding fails the build by default:

```yaml
- name: Check for GraphQL resolver N+1 patterns
  run: npx graphqln1 "src/**/*.ts"
```

Add `--strict` to also fail CI on DataLoader-misuse warnings (GN002) once a
codebase is clean of blockers and you want to hold that DataLoader
constructions stay at module/request scope going forward:

```yaml
- name: Check for GraphQL resolver N+1 patterns (strict)
  run: npx graphqln1 "src/**/*.ts" --strict
```

## Programmatic API

```ts
import { analyzeFiles } from "graphqln1";

const results = analyzeFiles({ patterns: ["src/resolvers.ts"], cwd: process.cwd() });
for (const result of results) {
  for (const finding of result.findings) {
    console.log(finding.rule, finding.file, finding.line, finding.message);
  }
}
```

`analyzeSourceFile(sourceFile: ts_morph.SourceFile)` is also exported for
callers that already have a ts-morph `Project`/`SourceFile` (e.g. an
existing lint pipeline) and want to avoid re-parsing.
