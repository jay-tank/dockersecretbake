# DETAILS

## The problem

An OpenAPI spec file and the Express code that's supposed to implement it
are two independent artifacts, maintained by hand, that nothing forces to
stay in sync. Two failure modes happen constantly in real codebases:

1. A route is removed from the code (a feature is retired, an endpoint is
   merged into another) but the OpenAPI spec entry is never deleted. The
   spec now documents an endpoint that returns 404 for every consumer who
   trusts it — a **phantom endpoint**.
2. A route is added to the code under deadline pressure ("I'll document it
   later") and the OpenAPI spec is never updated. The endpoint exists and
   works, but no consumer, and no spec-driven tooling (client codegen, API
   gateways, contract tests), knows it's there — **undocumented API
   surface**.

Both directions are invisible to normal CI: the spec file parses fine on
its own (it's valid YAML/JSON), the TypeScript/JavaScript compiles fine on
its own (it's valid Express code), and nothing cross-references the two
unless a human manually diffs them, which does not scale past a handful of
endpoints.

## What `apispeccodedrift` does

1. Parses the given OpenAPI 3.x spec file (JSON via `JSON.parse`, YAML via
   the `yaml` npm package — chosen by file extension) and extracts every
   `paths.<path>.<method>` entry for `get`/`post`/`put`/`delete`/`patch`
   into a normalized (method, path) pair. Non-method keys under a path item
   (`summary`, `parameters`, `description`, etc.) are ignored.
2. Uses `ts-morph` (the same TypeScript Compiler API wrapper
   `middlewareordergap` uses, and the same version pin, `^28.0.0`) to walk
   **every** `.ts`/`.js` file under the given source directory, recursively,
   and collect every `app.get/post/put/delete/patch(...)` and
   `router.get/post/put/delete/patch(...)` call with a string-literal path
   argument into the same normalized (method, path) shape. The call-shape
   recognition (`<identifier>.<method>(...)`, no full type-checking to
   confirm the identifier really is an Express app/router) mirrors the
   pattern `middlewareordergap` already uses for the same reason: full
   type-checking would require a working `tsconfig`/project graph for every
   scanned repo, and the `.get`/`.post` combination on an identifier is
   distinctly Express-shaped in practice.
3. Cross-references the two sets:
   - **AS001 (blocker)** — a spec operation with no matching route found
     anywhere in the scanned directory.
   - **AS002 (warning)** — a route registration with no matching spec
     entry. Suppressible per-path via `--ignore-path <glob>` for
     known-intentional undocumented routes (internal health checks, debug
     endpoints not meant for external consumers).

## Path-parameter normalization (exact rules)

OpenAPI and Express spell path parameters differently:

- OpenAPI: `/users/{id}` — curly-brace segments.
- Express: `/users/:id` — colon-prefixed segments.

`normalizePath()` (in `src/normalize.ts`) applies, in order:

1. Ensure a leading `/` (prepend one if missing).
2. Replace every `{name}` segment with `:name` via the regex
   `/\{([^}]+)\}/g` — this handles any brace-delimited parameter name,
   including OpenAPI's less common `{param*}` style-suffix syntax by
   treating the whole brace contents literally (so `{param*}` becomes
   `:param*`, which will simply not match a real Express `:param` segment —
   see "Out of scope" below).
3. Strip a trailing slash, unless the path is exactly `/` (the root path).

Express `:param` segments already match this shape and pass through
unchanged. Both the spec-extraction path (`extractSpecOperations`) and the
route-extraction path (`collectRoutesFromFile`) call the same
`normalizePath()` function, so `/users/{id}` (spec) and `/users/:id` (code)
normalize to the identical string `/users/:id` and match. Matching is then
a plain string-equality check on `"<method> <normalizedPath>"` — no glob or
regex matching is used for the core spec-vs-code comparison itself (only
`--ignore-path` uses glob matching, deliberately, since that's a
user-supplied exclusion list, not a structural comparison).

## Why directory-wide aggregation, unlike `middlewareordergap`

`middlewareordergap` deliberately analyzes **one file at a time**, because
its question — "is this route, in this file, positioned after the security
middleware also registered in this file?" — is only meaningful within a
single file's top-to-bottom registration order. Aggregating across files
would not make sense for that question; a route in file A has no
well-defined "order" relative to `app.use(helmet())` in file B without
resolving the whole require/import mount graph, which `middlewareordergap`
explicitly declines to do (see its own DETAILS.md).

`apispeccodedrift` asks a different, inherently app-wide question: "does
this endpoint exist **anywhere** in the running application?" A large
Express app commonly splits routes across many files — `usersRouter.ts`,
`ordersRouter.ts`, `adminRouter.ts` — each mounted onto the main `app` via
`app.use("/prefix", subRouter)` elsewhere. Scoping the analysis to a single
file would make the tool nearly useless for exactly the codebases it needs
to help: it would report every route in every file *other than* the one
you happened to point it at as an AS001 phantom endpoint, and every
documented spec path whose implementation lives in a different file the
same way. So `apispeccodedrift` recursively scans the entire given source
directory and aggregates all route registrations found across every
`.ts`/`.js` file into one flat set before comparing against the spec. This
also means `apispeccodedrift` does **not** currently resolve router mount
prefixes (`app.use("/api", apiRouter)`) — see "Out of scope" below — it
matches on the literal path string passed to each `.get/.post/...(...)`
call, not a fully resolved mount-path-plus-route-path.

## Out of scope for v0.1 (honest boundary)

- **Router mount-prefix resolution.** If `router.get("/users", ...)` is
  registered on a sub-router that is itself mounted with
  `app.use("/api/v1", usersRouter)` in another file, `apispeccodedrift`
  compares against the literal `/users` path found at the `router.get`
  call site — it does not trace `app.use(...)` mount calls to prepend
  `/api/v1`. If your spec documents `/api/v1/users`, either mount routers
  by writing the full path directly in each `.get/.post/...` call, or treat
  this as a known v0.1 limitation. Correctly resolving arbitrary mount
  graphs (including dynamically computed prefixes) is real, nontrivial
  work — tracking every `app.use(prefix, router)` call, resolving which
  router variable maps to which imported module, and handling
  conditionally-mounted or dynamically-prefixed routers — and is a
  reasonable direction for a future version, not a silent gap here.
- **Regex routes and wildcard segments beyond simple `:param`s.** Express
  supports registering a route with a regular expression
  (`app.get(/^\/users\/\d+$/, ...)`), and path-string wildcard/optional
  syntax beyond a plain `:param` (`*`, `:id?`, `:id(\\d+)`). None of these
  are extracted — `apispeccodedrift` only recognizes a plain string-literal
  path argument (`Node.isStringLiteral`) and skips anything else (regex
  literals, template literals, variables) entirely, the same way
  `middlewareordergap` skips non-literal paths. A route registered with a
  regex or non-`:param` wildcard segment is invisible to this tool in both
  directions — it will not be matched against the spec, and it will not be
  flagged as an AS002 undocumented route either, since it's never collected
  in the first place. This is a deliberate v0.1 scope line: statically
  resolving what set of literal paths a regex or `*`-wildcard actually
  matches is a much harder problem than literal-string comparison, and most
  real-world Express route registrations use plain string paths with
  `:param` segments.
- **Fastify and Koa.** Like `middlewareordergap`, this tool targets
  Express's `app.get/post/put/delete/patch(...)` / `router.get/post/...`
  call shape specifically, not Fastify's `fastify.register(...)`/route
  object API or Koa's middleware-composition model.
- **OpenAPI `servers`, base paths, and `$ref` resolution.** The spec parser
  reads `paths` directly; it does not resolve `$ref` pointers within
  operations (irrelevant here since only the path+method keys are used, not
  operation bodies) and does not account for a `servers` base path prefix —
  paths are compared exactly as written under `paths` in the spec.

## Honest comparison with runtime contract-testing tools

**Dredd, Prism, and Pact** are the closest tools in spirit but solve a
meaningfully different — and in some ways strictly harder — problem:

- **Dredd** and **Prism** both take an OpenAPI spec and a **running server**
  (Prism can also mock one from the spec) and send real HTTP requests to
  validate that actual responses match the documented shapes, status codes,
  and schemas.
- **Pact** does consumer-driven contract testing: a consumer records the
  requests/responses it expects, and a provider-side test replays them
  against a **running provider service** to verify the contract still
  holds.

All three genuinely do more than `apispeccodedrift` in one important
respect: they validate **runtime behavior** — actual response bodies,
status codes, headers, schema conformance — not just "does an endpoint
exist." A route that exists at the right path but returns the wrong shape,
a wrong status code, or an unexpected error is invisible to
`apispeccodedrift` and fully within scope for Dredd/Prism/Pact. This is a
real, meaningful capability gap in `apispeccodedrift`'s favor for those
tools, and it should be said plainly rather than glossed over.

What `apispeccodedrift` does that they don't: it is **pure static source
analysis** with **zero running server, zero test fixtures, and zero network
calls**. Dredd and Prism require a live (or mocked) server to hit; Pact
requires provider-side test infrastructure and a contract broker or file
exchange between consumer and provider teams. `apispeccodedrift` runs in
milliseconds against source code alone — no server startup, no test
database, no auth tokens to mint, no environment to stand up — which makes
it viable as a fast, zero-infrastructure pre-commit or CI gate that catches
the specific and common failure of "spec and code structurally disagree
about what endpoints exist" well before a heavier runtime contract-test
suite (which most teams don't run on every commit, precisely because it's
heavier) would catch the same drift. The two kinds of tools are
complementary, not competitive: a mature pipeline could run
`apispeccodedrift` on every commit for near-instant structural drift
detection, and Dredd/Prism/Pact in a slower nightly or pre-release stage
for full runtime contract validation.

## Distinction from `depnotice`

This workspace already has `depnotice` (`utility/github/depnotice`), a Go
CLI that diffs **two versions of the same OpenAPI spec** against each other
and flags backward-incompatible changes (removed fields, removed endpoints,
type changes) made without a prior deprecation notice. `depnotice` never
looks at source code at all — both of its inputs are spec files.

`apispeccodedrift` solves a structurally different problem: it diffs **one
spec against the actual application code that's supposed to implement it**.
`depnotice` answers "did this spec change break a promise to consumers
between two releases?"; `apispeccodedrift` answers "does this spec
currently, right now, match what the code actually does?" A codebase could
pass `depnotice` cleanly (no breaking spec-to-spec changes) while still
badly failing `apispeccodedrift` (half the documented endpoints don't
exist, because someone quietly ripped out routes without ever touching the
spec at all — which is not a "change between two spec versions" at all,
since the spec itself was never edited). The two tools check different
things about different input pairs and do not overlap.

## Gap analysis — does anything else already catch this?

A web search for existing free/open tooling that does exactly this
(OpenAPI-spec-vs-actual-source-code Express-route cross-referencing,
purely statically, with no running server) did not turn up a dedicated CLI.
The nearest neighbors are the runtime contract-testing tools above, which
require a live/mocked server and validate response shape rather than
"does the route registration exist"; OpenAPI-to-client codegen tools
(`openapi-generator`, `orval`) which generate code *from* a spec but don't
verify an existing, independently-written codebase's routes against it;
and generic OpenAPI linters (Spectral) which validate a spec file's
internal consistency and style, not its match against a separate codebase.
No tool was found that performs this specific static spec-vs-Express-code
structural drift check. This is a genuine, distinct gap that
`apispeccodedrift` fills.
