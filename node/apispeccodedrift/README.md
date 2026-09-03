# apispeccodedrift

Static analyzer CLI that cross-references an **OpenAPI 3.x spec** against the
**actual Express route registrations in your source code**, and flags drift
in both directions:

- an endpoint documented in the spec that no longer exists in the code
  (phantom endpoint / stale docs), and
- an endpoint registered in the code that was never added to the spec
  (undocumented API surface).

Specs drift from code constantly: someone removes a route and forgets to
touch the OpenAPI file, or adds a new one under deadline pressure and means
to "document it later." Nothing in a typical CI pipeline catches either
direction — the spec parses fine on its own, the code compiles fine on its
own, and the mismatch between them is invisible until a consumer hits a 404
for a documented endpoint, or discovers an undocumented one by accident. See
[DETAILS.md](./DETAILS.md) for the full gap analysis, including an honest
comparison against Dredd/Prism/Pact (runtime contract testing tools) and
against `depnotice` (this workspace's spec-vs-spec diff tool — a different
problem).

## Install

```bash
npm install --save-dev apispeccodedrift
```

## Usage

```bash
npx apispeccodedrift openapi.yaml src/
npx apispeccodedrift openapi.json src/ --json
npx apispeccodedrift openapi.yaml src/ --ignore-path "/internal/*" --strict
```

Example output:

```
In spec but not in code:
  error    AS001  GET /admin/reports is documented in the OpenAPI spec (as "/admin/reports")
  but no matching Express route was found anywhere in src/. This is either a phantom/removed
  endpoint or broken documentation.

In code but not in spec:
  warning  AS002  DELETE /users/:id is registered at src/app.ts:18:1 but has no matching entry
  in the OpenAPI spec. This is undocumented API surface.

apispeccodedrift: scanned 2 file(s), 4 spec operation(s), 5 route(s) found, 1 blocker(s), 2 warning(s).
```

Exit codes: `0` clean, `1` an AS001 blocker was found (or an AS002 warning
under `--strict`), `2` usage error. Full flag reference in
[docs/USAGE.md](./docs/USAGE.md).

## What it detects

- **AS001** (blocker) — a path+method documented in the OpenAPI spec has
  **no matching route** anywhere in the scanned source directory.
- **AS002** (warning) — a path+method registered in source has **no
  matching entry** in the spec. Use `--ignore-path <glob>` (repeatable) to
  exclude known-intentional undocumented routes (internal health checks,
  debug endpoints, etc.) from AS002.

Path parameters are normalized so `{id}` (OpenAPI) and `:id` (Express) match
— see [DETAILS.md](./DETAILS.md) for the exact normalization rules.

## Scope (v0.1)

Scans an entire source directory recursively and aggregates every
`app.get/post/put/delete/patch(...)` / `router.get/post/...(...)`
registration found across **all** `.ts`/`.js` files — this is deliberately
app-wide, unlike file-scoped tools, because "does this endpoint exist
anywhere in the app" is an app-wide question. Regex routes, wildcard
segments beyond simple `:param`s, and non-literal path arguments are out of
scope for v0.1. See [DETAILS.md](./DETAILS.md) for the full honest scope
boundary.

Parsing is done with [ts-morph](https://ts-morph.com/) for source code and
the [`yaml`](https://www.npmjs.com/package/yaml) package for spec files
(JSON specs parse directly with `JSON.parse`).

## License

MIT © 2026 Jay
