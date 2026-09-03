# middlewareordergap — Usage

## Command

```bash
middlewareordergap <file-or-glob...> [--json] [--strict]
```

One or more file paths or glob patterns, relative to the current working
directory or absolute, e.g.:

```bash
middlewareordergap src/app.ts
middlewareordergap "src/**/*.ts" "src/**/*.js"
middlewareordergap src/routes/*.ts --json --strict
```

## Flags

| Flag | Effect |
| --- | --- |
| `--json` | Emit machine-readable JSON to stdout instead of the human-readable text report. |
| `--strict` | Also exit with code `1` when a file has only MO002 warnings and no MO001 blockers. Without `--strict`, MO002-only results exit `0`. |
| `-h`, `--help` | Print the help text and exit `0`. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No findings, or only MO002 warnings without `--strict`. |
| `1` | At least one MO001 blocker finding, or (with `--strict`) at least one MO002 warning. |
| `2` | Usage error: no files/globs given, an unrecognized flag, the given patterns matched no files, or none of the matched files contain any recognizable Express-shaped `app`/`router` `.use`/route calls at all. |

## What counts as "Express-shaped"

Any call of the form `<identifier>.use(...)`, `<identifier>.get(...)`,
`<identifier>.post(...)`, `<identifier>.put(...)`, `<identifier>.delete(...)`,
or `<identifier>.patch(...)` — the identifier is typically `app` or `router`
(including one created via `express.Router()`), but v0.1 does not run full
type-checking to confirm the identifier really is an Express app/router; it
matches on the call shape. This means a same-named method on an unrelated
object (e.g. a custom class with its own `.get(...)`) could in principle be
picked up — in practice this is rare because `.use(...)` combined with HTTP
verb methods on the same object is a distinctly Express-shaped pattern.

## Middleware classification

| Category | Matched patterns |
| --- | --- |
| `helmet` | `helmet()` |
| `cors` | `cors()` |
| `auth` | `authenticate`, `requireAuth*`, `isAuthenticated`, `ensureLoggedIn`, `ensureAuthenticated`, `passport.authenticate(...)`, or an identifier containing `authMiddleware`/`authenticationMiddleware`/etc. |
| `rate-limit` | `rateLimit(...)` (express-rate-limit) or any argument text matching `rate-limit`/`rate_limit`/`ratelimit` |
| `other` | anything else — tracked, never flagged |

## JSON output shape

```jsonc
{
  "filesAnalyzed": 1,
  "blockerCount": 1,
  "warningCount": 0,
  "findings": [
    {
      "rule": "MO001",
      "severity": "blocker",
      "file": "/abs/path/src/app.ts",
      "line": 14,
      "column": 1,
      "method": "get",
      "path": "/admin",
      "category": "helmet",
      "laterRegistrationLine": 18,
      "message": "GET /admin is registered before helmet() is applied (app.use(...) for it is on line 18) — this route runs without it. Move that app.use(...) above this route registration."
    }
  ]
}
```

`laterRegistrationLine` is `null` when that middleware category is never
registered anywhere in the file at all (not just "later" — absent
entirely).

## CI integration

Run it as a check step; an MO001 finding fails the build by default:

```yaml
- name: Check Express middleware registration order
  run: npx middlewareordergap "src/**/*.ts"
```

Add `--strict` to also fail on MO002 (missing rate-limit ordering) findings:

```yaml
- name: Check Express middleware registration order (strict)
  run: npx middlewareordergap "src/**/*.ts" --strict
```

## Scope boundary

See [../DETAILS.md](../DETAILS.md) for the full honest scope: single-file,
source-order analysis only (no cross-file/mount-graph tracing), Express
(and Express-shaped `app.use`/`app.get` APIs) only — not Fastify or Koa.
