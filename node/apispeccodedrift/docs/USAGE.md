# apispeccodedrift — Usage

## Command

```bash
apispeccodedrift <spec-file> <source-dir> [options]
```

- `<spec-file>` — path to an OpenAPI 3.x spec, JSON or YAML. Detected by
  file extension: `.json` is parsed as JSON, anything else (`.yaml`, `.yml`,
  or no extension) is parsed as YAML (which is also valid for JSON content,
  so a `.yml`-less JSON file still works).
- `<source-dir>` — directory scanned **recursively** for `.ts`/`.js` source
  files (`node_modules` and `dist` subdirectories are excluded).

```bash
apispeccodedrift openapi.yaml src/
apispeccodedrift openapi.json src/ --json
apispeccodedrift openapi.yaml src/ --ignore-path "/internal/*" --ignore-path "/debug/*"
apispeccodedrift openapi.yaml src/ --strict
```

## Flags

| Flag | Effect |
| --- | --- |
| `--ignore-path <glob>` | Exclude routes whose normalized path matches this glob from AS002 reporting. Repeatable — pass it multiple times to exclude several patterns. Supports `*` (any run of characters) and `?` (exactly one character); no brace expansion or character classes. |
| `--json` | Emit machine-readable JSON to stdout instead of the human-readable text report. |
| `--strict` | Also exit with code `1` when the only findings are AS002 warnings and no AS001 blockers. Without `--strict`, AS002-only results exit `0`. |
| `-h`, `--help` | Print the help text and exit `0`. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No findings, or only AS002 warnings without `--strict`. |
| `1` | At least one AS001 blocker finding, or (with `--strict`) at least one AS002 warning. |
| `2` | Usage error: missing arguments, an unrecognized flag, the spec file not found or unparseable, the source directory not found, or no `.ts`/`.js` files found under it. |

## Path-parameter normalization

OpenAPI and Express use different syntax for path parameters:

- OpenAPI: `/users/{id}`
- Express: `/users/:id`

`apispeccodedrift` normalizes every path — from both the spec and the
source code — into the Express `:param` shape before comparing, so
`/users/{id}` in the spec correctly matches `app.get("/users/:id", ...)` in
the code. A trailing slash is also stripped (except for the root path `/`
itself). See [../DETAILS.md](../DETAILS.md) for the exact rules and their
edge cases.

## What counts as a route registration

Any call of the form `<identifier>.get(...)`, `<identifier>.post(...)`,
`<identifier>.put(...)`, `<identifier>.delete(...)`, or
`<identifier>.patch(...)` where the first argument is a **string literal**
path. The identifier is typically `app` or `router` (including one created
via `express.Router()`); v0.1 does not run full type-checking to confirm the
identifier really is an Express app/router — it matches on call shape, the
same approach `middlewareordergap` uses. `app.use(...)` calls are never
treated as route registrations.

Non-literal paths (built from a variable or template expression) are
skipped entirely — see [../DETAILS.md](../DETAILS.md) for why this is an
honest v0.1 boundary rather than a silent gap.

## JSON output shape

```jsonc
{
  "filesScanned": 2,
  "specOperationCount": 4,
  "routeCount": 5,
  "blockerCount": 1,
  "warningCount": 2,
  "findings": [
    {
      "rule": "AS001",
      "severity": "blocker",
      "method": "get",
      "path": "/admin/reports",
      "message": "GET /admin/reports is documented in the OpenAPI spec (as \"/admin/reports\") but no matching Express route was found anywhere in src/. This is either a phantom/removed endpoint or broken documentation."
    },
    {
      "rule": "AS002",
      "severity": "warning",
      "method": "delete",
      "path": "/users/:id",
      "message": "DELETE /users/:id is registered at src/app.ts:18:1 but has no matching entry in the OpenAPI spec. This is undocumented API surface.",
      "route": {
        "method": "delete",
        "rawPath": "/users/:id",
        "normalizedPath": "/users/:id",
        "file": "/abs/path/src/app.ts",
        "line": 18,
        "column": 1
      }
    }
  ]
}
```

AS002 findings carry a `route` object pointing at exactly where the
undocumented route was registered. AS001 findings have no `route` — by
definition, no matching route was found.

## CI integration

Run it as a check step; an AS001 finding fails the build by default:

```yaml
- name: Check OpenAPI spec against actual routes
  run: npx apispeccodedrift openapi.yaml src/
```

Add `--strict` to also fail on AS002 (undocumented route) findings, and
`--ignore-path` to exclude known-intentional undocumented routes:

```yaml
- name: Check OpenAPI spec against actual routes (strict)
  run: npx apispeccodedrift openapi.yaml src/ --strict --ignore-path "/internal/*"
```

## Scope boundary

See [../DETAILS.md](../DETAILS.md) for the full honest scope: directory-wide
aggregation of route registrations (unlike single-file tools), Express (and
Express-shaped `app.get`/`router.get` APIs) only, literal string paths only,
and a comparison with runtime contract-testing tools (Dredd/Prism/Pact) and
with `depnotice` (spec-vs-spec, not spec-vs-code).
