# DETAILS

## The problem

TypeScript's `as SomeType` (and the legacy `<SomeType>value` angle-bracket
syntax) is a **compile-time-only** assertion. It tells the type checker
"trust me, this value is a `SomeType`" and does **zero** runtime checking.
When the value actually comes from outside the program's control — an HTTP
response body, a webhook payload, `req.body`/`req.query`/`req.params` in an
Express-shaped handler, or any `JSON.parse(...)` on an externally-sourced
string — that assertion is a lie the type system cannot catch. If the real
payload differs (a missing field, a wrong type, a malformed or adversarial
body), the program proceeds believing it holds a well-shaped value it does
not actually have. Consequences range from a crash on the first
`undefined.property` access to, more seriously, downstream logic (auth
checks, database writes, business rules) trusting attacker-controlled data
because "TypeScript already checked it" — it didn't.

This is one of the most common TypeScript footguns in real codebases,
precisely because the type checker's silence reads as safety.

## Prior art and honest gap analysis

**Zod, io-ts, class-validator, ajv, etc.** solve the problem once a team
adopts them consistently — but nothing *enforces* that adoption, or catches
the places a team forgot to.

**`@typescript-eslint/no-unsafe-type-assertion`** (and the closely related
community rule proposals, e.g. `typescript-eslint#8723`) is the closest
existing tool. It flags an `as`/`<T>` assertion whose source type is `any`
or `unknown` and whose target type is a narrower, more specific type —
i.e., "you are narrowing away from a wide/unsafe type via a compile-time
cast." This is a **useful, real rule**, but it is a fundamentally different,
much broader signal than what `untrustedcastgap` targets:

- It fires on **every** `as`/`<T>` narrowing assertion in a codebase whose
  source type is `any`/`unknown` — including assertions on values that
  originated entirely inside the program (a `JSON.stringify`/re-parse
  round-trip of already-validated internal state, a deliberately
  loosely-typed internal cache, a test fixture, a `Record<string, unknown>`
  built up by trusted code). None of those are "untrusted external data" —
  they're legitimate, often unavoidable, internal-data assertions. In a
  codebase with even a modest amount of `any`/`unknown` plumbing, this
  produces a **lot** of noise, and teams commonly end up suppressing or
  disabling the rule wholesale rather than triaging every hit.
- It has **no concept of "this value came from an untrusted external JSON
  source"** — no special-casing of `fetch`/`axios` response bodies, webhook
  handlers, or `req.body`. A cast on a `fetch().json()` result and a cast on
  a locally-constructed `Record<string, unknown>` look identical to it.
- It has **no concept of "was this validated at runtime before use"** — it
  cannot tell the difference between a cast that's the only check ever
  performed and a cast on a value a `zod.parse()` call already validated
  three lines earlier (a legitimate, common, and safe pattern: parse into
  `unknown`, validate, then a narrowing `as` on the *already-validated*
  result is often redundant-but-harmless, not dangerous).

`untrustedcastgap` intentionally does the **opposite** trade-off: instead of
flagging every `any`/`unknown`-narrowing assertion everywhere (broad,
noisy, source-agnostic), it flags **only** the specific, high-signal pattern
of an untrusted-external-JSON-source flowing directly into an `as` cast with
**no** validation call anywhere in the enclosing function. This is
narrower, but the findings it does produce are almost always worth looking
at, because the source is externally controlled and no check ran at all.

Neither this tool nor `no-unsafe-type-assertion` was found (as of this
writing) to specifically target the "untrusted JSON source → immediate `as`
→ no validation" pattern as its primary, narrow signal — the ESLint side of
the ecosystem addresses the general "casts narrow away safety" problem, not
this specific boundary-validation gap. `untrustedcastgap` is also
deliberately narrower in *source* than this workspace's existing
`shapelint` package, which targets LLM SDK response shapes specifically;
`untrustedcastgap` covers any untrusted-JSON source (generic HTTP
fetch/axios, webhooks, Express request bodies), not just LLM API calls.

## Detection algorithm (v0.1)

For every `.ts`/`.tsx` file passed in:

1. **Find `as`/`<T>` type-assertion nodes**, via ts-morph's `AsExpression`
   and `TypeAssertionExpression` AST kinds. Skip `as const`, `as unknown`,
   and `as any` — none of these claim a *specific* external shape.
2. **Classify the cast's target expression** (after unwrapping
   parentheses/`await`) as an untrusted JSON source, either directly or via
   a traced local variable:
   - **`fetch-json`**: `<expr>.json()` where `<expr>`'s text matches a
     `fetch(...)`/`axios.<method>(...)` call chain, *or* is a bare
     identifier that (in the same enclosing function or module scope) was
     declared as `const/let/var <id> = [await] fetch(...)` /
     `axios.<get|post|put|delete|patch|request>(...)`.
   - **`json-parse`**: a `JSON.parse(...)` call, direct or via a traced
     local variable declared from one.
   - **`express-body`**: `req.body` / `req.query` / `req.params` where the
     enclosing function's matching parameter is named `req`/`request`
     (case-insensitive) or has a type annotation containing `Request`.
3. **Search the enclosing function's full text** (or the module scope, for
   a cast outside any function) for a validation-shaped call:
   `.parse(`/`.safeParse(` (zod-shaped; `JSON.parse` is explicitly excluded
   so it isn't mistaken for its own validation), `.decode(` (io-ts-shaped),
   `validate(`/`validateOrReject(` (class-validator-shaped), `ajv.compile(`
   (ajv-shaped), or a call to a locally-named function matching
   `is[A-Z]...`/`validate[A-Z]...`/`assert[A-Z]...` (a type-guard naming
   heuristic).
4. **Classify the finding**:
   - **UC001** (blocker) — no validation-shaped call found anywhere in the
     function at all.
   - **UC002** (warning) — a validation-shaped call *is* present in the
     function, but it doesn't appear (via a same-line-ish proximity check
     against the traced variable name) to specifically validate the value
     being cast. This includes validating a *different* variable, or code
     structured such that the relationship between the validation call and
     the cast can't be confirmed from text proximity alone.

## Documented limitations

This is a **pragmatic, function-body-scoped heuristic**, not full
interprocedural or cross-file dataflow analysis. Concretely:

- **No cross-function tracing.** If validation happens inside a helper
  function called from the cast's function (e.g. `const user =
  validateAndCast(data)` where `validateAndCast` internally calls
  `UserSchema.parse`), `untrustedcastgap` cannot see inside that helper. It
  will only recognize this as validated if the helper's *call site* name
  matches the `is`/`validate`/`assert` naming heuristic.
- **No cross-file tracing.** A value passed to another module's function
  for validation is invisible to this tool; the analysis stays within the
  same file entirely.
- **Text-proximity, not control-flow, for UC001 vs. UC002.** The distinction
  between "validated" (no finding), "not clearly wired to this cast"
  (UC002), and "no validation at all" (UC001) is based on whether a
  validation call's text mentions the same variable name within the same
  function, not on actually tracing whether that call executes on the path
  before the cast. A validation call inside a comment, a disabled `if
  (false)` branch, or unreachable code would incorrectly suppress a finding.
- **Source detection is pattern-based**, not type-based. `axios`'s common
  `response.data` access pattern (as opposed to `fetch`'s `.json()`) is
  **not** currently recognized as an untrusted source — only an explicit
  `.json()` call on a fetch/axios-shaped receiver, `JSON.parse(...)`, and
  Express `req.body`/`req.query`/`req.params` are. Extending source
  recognition to `axios`'s `.data` property and other frameworks (Fastify,
  Koa, Next.js route handlers) is future work.
- **Express detection relies on naming/typing conventions** (`req`/`request`
  parameter name, or a type annotation containing `Request`). A handler
  whose parameter is named unconventionally and left untyped will not be
  recognized.

These trade-offs are deliberate: a tool that tried to be fully sound across
files and control flow would need a much heavier static-analysis engine and
would still hit the halting-problem-shaped limits of any static tool. The
goal here is a fast, dependency-light CLI that catches the overwhelmingly
common, single-function version of this footgun with a low false-positive
rate, and is honest about what it cannot see.
