# middlewareordergap

Static analyzer CLI that flags **Express routes registered before a
security-relevant middleware in the same file** — helmet, CORS, an
authentication middleware, or a rate limiter.

Express applies middleware and route handlers in **registration order**, not
by what's declared "in the file" in some position-agnostic sense. A route
registered above `app.use(helmet())` runs with no helmet headers, even
though a quick read of the file makes it look protected. This is a real,
easy-to-introduce bug — see [DETAILS.md](./DETAILS.md) for the full gap
analysis, including why existing ESLint tooling (which checks middleware
*presence*, not registration *order*) misses it.

## Install

```bash
npm install --save-dev middlewareordergap
```

## Usage

```bash
npx middlewareordergap src/app.ts
npx middlewareordergap "src/**/*.ts" --json
npx middlewareordergap src/app.ts --strict
```

Example output:

```
src/app.ts
  14:1  error    MO001  GET /admin is registered before helmet() is applied (app.use(...)
  for it is on line 18) — this route runs without it. Move that app.use(...) above this
  route registration.

middlewareordergap: analyzed 1 file(s), 1 blocker(s), 0 warning(s).
```

Exit codes: `0` clean, `1` an MO001 blocker was found (or an MO002 warning
under `--strict`), `2` usage error. Full flag reference in
[docs/USAGE.md](./docs/USAGE.md).

## What it detects

- **MO001** (blocker) — a route (`app.get/post/put/delete/patch(...)` or the
  same on a `router`) is registered in source order before the first
  `app.use(...)`/`router.use(...)` for **helmet**, **cors**, or an
  **auth**-shaped middleware (`authenticate`, `requireAuth*`,
  `isAuthenticated`, `ensureLoggedIn`, `passport.authenticate(...)`, etc.) in
  that same file.
- **MO002** (warning) — same idea, but for a rate limiter
  (`rateLimit(...)`/express-rate-limit) specifically — kept as a separate,
  lower-severity code since an absent rate limiter is a real but less acute
  risk than missing helmet/CORS/auth.

Routes preceded only by unrelated middleware (logging, compression, body
parsers, etc.) are never flagged.

## Scope (v0.1)

Single-file, source-order analysis only. `middlewareordergap` does **not**
trace across files/modules — a router that registers `helmet()` in one file
and gets mounted with `app.use('/api', apiRouter)` in another is outside
this tool's scope in v0.1. See [DETAILS.md](./DETAILS.md) for the full
honest scope boundary, including why Fastify/Koa are out of scope (different
middleware/plugin APIs).

Parsing is done with [ts-morph](https://ts-morph.com/), a TypeScript
Compiler API wrapper, so `middlewareordergap` understands real
TypeScript/JavaScript syntax rather than regexing source text.

## License

MIT © 2026 Jay
