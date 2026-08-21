# graphqln1 — Design Details

## The gap this fills

GraphQL's N+1 problem is well documented and well understood at the
*runtime* level: a list field resolves N parent rows, and a nested field
resolver on each row issues its own query, turning what should be one
query (or one batched query) into N+1 queries. The fix — DataLoader,
batching keyed lookups per request — is also well documented.

What is missing is *static, source-level* detection that a given resolver
is written in the N+1 shape before it ever runs. A web search (August
2026) for existing tooling in this space turned up:

- Abundant explanatory content on the N+1 problem and DataLoader as the
  fix (graphql-js docs, Apollo docs, GraphQL Modules "recipes",
  blog/tutorial posts) — none of it a static analysis tool.
- `eslint-plugin-graphql` (Apollo) — validates GraphQL query *strings*
  embedded in client code against a schema (unused fields, invalid
  fragments). It does not look at server-side resolver *implementations*
  at all.
- Runtime/observability approaches (OpenTelemetry tracing of resolver
  spans, query-count metrics) — these detect N+1 behavior *after* it
  happens in a running system, by counting actual database round-trips.
  They require instrumentation, traffic, and a dashboard to notice the
  regression; they say nothing about a resolver that hasn't been exercised
  yet, and they don't run as a CI gate on source code.

No tool was found that reads resolver source (Apollo Server / graphql-js /
Yoga / Mercurius resolver map definitions in JS/TS) and statically flags
"this field resolver makes a per-parent-row async call with no DataLoader
usage anywhere in the module" — i.e. a source-level lint that runs in CI
before the code ships, independent of traffic or tracing infrastructure.

### Explicit non-overlap with `graphlock` / `gqlvet`

This workspace's own utility catalog already contains two GraphQL-adjacent
entries, and `graphqln1` is deliberately scoped to not duplicate either:

- **`graphlock`** and **`gqlvet`** operate at the **schema** level: query
  depth/complexity limits, introspection exposure, and similar
  schema-shape footguns that a malicious or careless *client query* can
  trigger against a *published schema*. They do not read resolver
  function bodies, and they have no opinion on whether a resolver batches
  its data fetches.
- **`graphqln1`** operates at the **resolver implementation** level: it
  reads the TypeScript/JavaScript source of the resolver functions
  themselves and flags a specific missing-batching *code shape*,
  independent of the schema and independent of any query ever being sent
  against it. A schema can pass every `graphlock`/`gqlvet` check (bounded
  depth, no introspection in production) and still have every resolver
  written in the N+1 shape underneath — that is precisely the gap
  `graphqln1` targets. Conversely, `graphqln1` has nothing to say about
  query depth or introspection; it will not flag a resolver that batches
  correctly no matter how deep the schema allows clients to query.

## Why ts-morph

`graphqln1` parses target source files with
[ts-morph](https://ts-morph.com/), a navigable, ergonomic wrapper over the
TypeScript Compiler API. The alternatives considered:

- **Raw TypeScript Compiler API** — the underlying engine ts-morph itself
  wraps; usable directly, but its raw `ts.Node` traversal (manual
  `forEachChild`, no `getDescendantsOfKind`/`getText()` conveniences) makes
  the pattern-matching in `resolverMap.ts`/`detect.ts` substantially more
  verbose for the same result.
- **Regex/text scanning** — fast and dependency-free, but cannot
  distinguish a resolver map's nested object-literal-of-functions shape
  from an arbitrary config object, cannot reliably identify which
  identifier is the first parameter of a specific function, and would
  produce far more false positives/negatives than an AST-based approach.
- **`@babel/parser` + `@babel/traverse`** — viable for JS, weaker default
  support for the extent of TypeScript-specific syntax this tool also
  needs to parse (plain `.ts` resolver files, type annotations on resolver
  parameters).

ts-morph gives real AST traversal (`getDescendantsOfKind`,
`getParameters()`, `getBodyText()`) with an ergonomic API, and both `.ts`
and `.js` resolver files parse through the same `Project`/`SourceFile`
pipeline without a separate JS-specific code path.

## Detection: resolver-map recognition (`src/resolverMap.ts`)

`findResolverMaps` recognizes the standard graphql-js / Apollo Server
"resolver map" shape: an object literal whose top-level properties are
themselves object literals, and whose second-level properties are all
function-like (arrow function, function expression, or object-method
shorthand). This deliberately does **not** require the outer keys to be
named `Query`/`Mutation` — most of a real resolver map's keys are custom
GraphQL type names (`User`, `Post`, ...) — but the two-level
object-of-objects-of-functions nesting is what distinguishes a resolver
map from an arbitrary config object, and is checked structurally rather
than by name.

### Known limitation: class-based decorator resolvers

TypeGraphQL/NestJS-style resolvers declare fields as decorated class
methods:

```ts
@Resolver(() => User)
class UserResolver {
  @FieldResolver()
  posts(@Root() parent: User, @Ctx() context: Context) { ... }
}
```

This shape was evaluated for v0.1 and explicitly **descoped**: reliably
identifying which class is a GraphQL resolver (via `@Resolver()`),
which method is a field resolver (via `@FieldResolver()`/`@Query()`/
`@Mutation()`), and which decorated parameter is the parent object (via
`@Root()`, which can appear in any parameter position, unlike the
positional `parent` argument in the plain resolver-map shape) requires
decorator-argument evaluation and per-framework decorator-name knowledge
that would either be shallow enough to be unreliable or would need
per-framework configuration to do properly. Rather than ship a
best-effort implementation that silently misses or mis-flags decorator-
based resolvers, v0.1 is scoped to the plain object-literal resolver map
only, and class-based decorator resolver support is left as documented
future work.

## Detection: the N+1 shape (`src/detect.ts`)

For every recognized field resolver:

1. **GN002 first** — any `new DataLoader(...)` construction found as a
   descendant *inside that resolver's own function body* is flagged as a
   warning: DataLoader instances are meant to live for the lifetime of one
   request (or the whole process, for cross-request-safe batch functions),
   not be re-created per field resolution, which gives each row its own
   loader with an effective batch size of one.
2. **GN001** — within the same resolver, if:
   - the resolver's first parameter (canonically `parent`/`root`) has a
     resolvable identifier name (not a destructuring pattern — see
     limitations below), and
   - the resolver body contains a call expression whose callee text
     matches a heuristic async-fetch/query shape (`db.`, `prisma.`,
     `axios.`, bare `fetch(`, `.findOne(`, `.findUnique(`, `.query(`), and
   - that call's argument list's source text contains a property access on
     the first parameter's name (e.g. `parent.id`, `root.userId`), and
   - neither `context.loaders.<name>.load(...)` appears in that resolver's
     body, nor `new DataLoader(...)` appears **anywhere else in the same
     source file** (module-scoped or request-scoped DataLoader
     construction is exactly the correct pattern, so its presence anywhere
     in the module is treated as evidence the codebase already batches
     this kind of access, even if this specific resolver doesn't call it —
     narrowing that further would require full data-flow analysis, out of
     scope for v0.1's heuristic approach)

   then it's reported as GN001: a per-parent-row query with no batching in
   sight.

## Honest limitations (false positives / false negatives)

This is heuristic identifier-shape matching over source text and AST
node kinds, **not** full type-flow or data-flow analysis. Concretely:

- **False negatives:**
  - A resolver whose first parameter is destructured (`({ id }) => ...`)
    is skipped entirely rather than guessed at, because the destructured
    binding name (`id`) is indistinguishable from any other local
    variable named `id` once the AST search is purely textual. This is a
    conservative choice: it silently misses real N+1 code rather than
    risk-flagging unrelated destructured locals.
  - An async call that doesn't match one of the heuristic callee
    prefixes/patterns (custom repository method names, ORMs other than
    the ones named, a wrapped/aliased fetch helper) will not be
    recognized as a query call at all.
  - A per-parent identifier passed through an intermediate variable
    (`const id = parent.id; db.findOne(id)`) is not currently traced —
    only a direct property-access expression inside the call's argument
    list is matched.
  - Batching implemented via a mechanism other than DataLoader (a
    hand-rolled per-request cache/batch queue) is invisible to this tool;
    only `new DataLoader(...)` and `*.loaders.*.load(...)` are recognized
    batching signals.
  - Class-based decorator resolvers are not analyzed at all (see above).
- **False positives:**
  - Module-wide DataLoader-presence suppression (point 3 above) can go
    the other way too: if a module happens to construct an unrelated
    DataLoader for a different field while a genuinely un-batched N+1
    resolver sits nearby in the same file, that resolver's GN001 finding
    is suppressed even though it isn't actually batched. Splitting
    unrelated resolvers into separate modules avoids this; a future
    version could narrow the check per-resolver by tracing which loader
    instance (if any) a given resolver actually references.
  - A call matching the heuristic patterns (e.g. `.query(...)`) that is
    not actually a database/HTTP call (a coincidentally-named local method)
    can be flagged even though it isn't a real N+1 source.
  - A resolver that reads `parent.id` for a reason unrelated to an outward
    fetch, but happens to also call a matching async function elsewhere in
    the same statement/argument list, can trigger a spurious match — the
    check is "does this call's argument text contain
    `<firstParam>.<property>`", not "is this specific value the actual
    argument driving the query".

If precision matters more than recall for a given codebase, treat GN001
findings as a starting list to manually confirm, not an infallible ground
truth — this is explicitly the trade-off of a fast, dependency-light,
AST-heuristic static check versus a full type-checked data-flow analysis.

## Build

Mirrors `schemadrift`'s tsup setup: dual ESM (`dist/index.js`) + CJS
(`dist/index.cjs`) output via tsup, with type declarations generated by a
separate `tsc --emitDeclarationOnly` pass (tsup's own `dts` bundling is
turned off, and `typescript` is pinned to `^5.9.3` rather than the newer
TS7 line, because TS7 removed Compiler-API surface that tsup's dts
bundling step relies on) and `dist/index.d.cts` copied from
`dist/index.d.ts` so both module systems get typed. The CLI (`src/cli.ts`)
is built as a second tsup entry point and shipped as the `graphqln1` bin
in both `.js` and `.cjs` form; `package.json#bin` points at the `.cjs`
build for maximum compatibility with `require`-based global installs.

Unlike `schemadrift`/`confmigrate`, `graphqln1` depends on `typescript` at
**runtime**, not just as a dev/type-checking dependency: it uses `ts-morph`
(which itself wraps a `typescript` install) to parse arbitrary target
codebases' resolver files at analysis time, so `typescript` is a
`dependencies` entry, pinned to the same `^5.9.3` line for the same
TS7/Compiler-API reason.
