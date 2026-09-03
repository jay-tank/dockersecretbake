# DETAILS

## The bug

Express (and Express-shaped frameworks/routers — anything exposing the same
`app.use(...)` / `app.get/post/put/delete/patch(...)` registration API, e.g.
an `express.Router()` instance) applies middleware and route handlers in
**registration order**, not declaration-position-agnostically and not by
some later static analysis of "what covers what." A request runs through
handlers in exactly the order `app.use(...)` / `app.METHOD(...)` calls
executed at require/import time.

That means this is a real bug, not a style nit:

```js
const app = express();

app.get("/admin", adminHandler);   // registered FIRST — runs with NO helmet headers

app.use(helmet());                 // registered second — too late for /admin

app.get("/status", statusHandler); // registered AFTER helmet — this one IS protected
```

A quick read of this file makes it look safe — `helmet()` is right there,
clearly in use. But `/admin` was registered before it, so every request to
`/admin` runs without helmet's security headers. The same shape applies to
`cors()`, an authentication middleware (`app.use(authenticate)`), or a rate
limiter (`app.use(rateLimit(...))`) registered after some routes. This is an
easy mistake to introduce — adding a new route above an existing
`app.use(...)` block during a refactor, or adding a new `app.use(...)` at the
bottom of a growing file without checking what's already above it.

## What `middlewareordergap` does

It walks a single JS/TS file top-to-bottom in **source order** (statement
position — the same order Express executes at require time for calls with no
conditional branching), using `ts-morph`, and tracks:

- Every `app.use(...)` / `router.use(...)` call, classified as:
  - **helmet** — `helmet()`
  - **cors** — `cors()`
  - **auth** — matches common auth-middleware naming: `authenticate`,
    `requireAuth*`, `isAuthenticated`, `ensureLoggedIn`,
    `ensureAuthenticated`, `passport.authenticate(...)`, or an identifier
    containing `authMiddleware`/`authenticationMiddleware`/etc.
  - **rate-limit** — `rateLimit(...)` (express-rate-limit) or any argument
    text matching `rate-limit`/`rate_limit`/`ratelimit`
  - **other** — anything else (logging, compression, body-parsers, etc.) —
    tracked for completeness, never flagged
- Every `app.get/post/put/delete/patch(...)` / `router.get/post/...(...)`
  route registration, with its path (if a string literal) and line number.

Findings:

- **MO001 (blocker)** — a route is registered before the first `.use(...)`
  for **helmet**, **cors**, or an **auth**-shaped middleware in the same
  file. One finding per still-missing security category at that point in the
  file, so a route missing both helmet and auth gets two MO001 findings.
- **MO002 (warning)** — a route is registered before the first rate-limiter
  `.use(...)` in the same file. Kept as a separate, lower-severity code
  because an absent rate limiter is a real but less acute risk than missing
  helmet/CORS/auth entirely — `--strict` promotes it to a failing exit code
  for teams that want to gate on it too.

Routes preceded by unrelated middleware (morgan, compression, body-parsers,
etc.) are never flagged — those middlewares carry no security classification.

## Honest scope boundary (v0.1)

**Single-file, source-order analysis only.** A very common real-world layout
mounts middleware in a completely different module:

```js
// api-router.js
const router = express.Router();
router.use(helmet());       // <- registered here, in this file
router.get("/admin", ...);

// app.js
app.use("/api", apiRouter); // <- mounted here, in a DIFFERENT file
```

`middlewareordergap` v0.1 does **not** trace across files or follow
`app.use("/mount", importedRouter)` into the imported module's own
registration order. Each file is analyzed independently, on its own
top-to-bottom order. If your project splits routers and their protective
middleware across files, run `middlewareordergap` against each file that
does its own `app.use(...)`/`router.use(...)` + route registration, and be
aware that a route file mounted after a security middleware elsewhere in the
app tree is outside what this tool checks. This is a deliberate v0.1
boundary, not a silent gap — cross-file/mount-graph tracing is a reasonable
direction for a future version but is real, nontrivial work (resolving
`require`/`import` targets, following dynamic mount paths, handling
conditionally-mounted routers) that is out of scope here.

Also out of scope for v0.1:
- Fastify and Koa: both have fundamentally different middleware/plugin APIs
  (`fastify.register(...)`, Koa's `app.use((ctx, next) => ...)` composition
  model) — this tool targets Express and Express-shaped `app.use`/`app.get`
  APIs specifically, not those frameworks.
- Non-literal route paths (a path built from a variable or template
  expression) are still tracked for ordering purposes but reported with
  `path: null` since the literal text isn't statically known.
- Conditional or dynamically-constructed registration (e.g. `.use(...)`
  called inside an `if` block, or route registration inside a loop) is
  still visited in AST/textual order — the tool does not model runtime
  control flow, so a middleware registered only under some conditions is
  still treated as "registered" from that point in the source onward.

## Gap analysis — does anything else already catch this?

**ESLint**: ESLint operates on generic JS/TS syntax and scope information —
it has no concept of an HTTP request lifecycle or of what "registering a
route" or "applying middleware" means semantically. There is no built-in
ESLint rule for Express registration-order safety, and dedicated
Express-specific ESLint plugins are sparse and none found (as of this
writing) implement a rule that tracks `app.use(...)` vs. `app.get/post/...`
call ordering to flag routes missing security middleware. Generic rules like
`no-unreachable` or import-order rules do not apply — this is a
framework-semantics problem, not a JS-syntax problem.

**`originbolt`** (this workspace's own existing tool): flags CSRF protection
that has been **explicitly disabled** via a pattern scan (`@csrf_exempt`,
`WTF_CSRF_ENABLED = False`, `ignoreMethods` on `csurf`, etc.) across Django,
Flask, Express, and Rails. It is a single-signal, line/pattern-based gate for
protection turned **off**. It does not analyze middleware **registration
order** at all — a file can have CSRF protection correctly enabled and
`originbolt` reports nothing, while still having routes registered before
that protection is wired up, which `originbolt` has no mechanism to see. The
two tools check different, non-overlapping bug classes.

**`eslint-plugin-express-security`**: the closest tool found via web search.
It has rules like `require-helmet`, `no-permissive-cors`, and
`require-rate-limiting` that check whether `helmet()`/`cors()`/a rate
limiter is **present anywhere** in the app's middleware chain — a pure
presence/absence check via AST shape matching ("a missing `app.use`, an
`origin: true`, ..."). It does **not** track registration order relative to
routes: a file with `app.get('/admin', ...)` registered before
`app.use(helmet())` passes its `require-helmet` rule cleanly, because
`helmet()` is present in the file — the rule has no notion of where. That is
exactly the registration-order bug `middlewareordergap` targets and
`eslint-plugin-express-security` does not.

Other generic security linters (e.g. `eslint-plugin-security`) focus on
unsafe API usage patterns (`eval`, `child_process`, regex DoS, etc.), not
middleware presence or ordering at all. No dedicated CLI/linter was found
that specifically tracks Express `app.use(...)` vs. route-registration
source order to flag routes missing helmet/CORS/auth/rate-limit protection
due to registration order. This is a genuine, distinct gap that
`middlewareordergap` fills.
