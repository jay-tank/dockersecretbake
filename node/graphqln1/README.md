# graphqln1

Static analyzer CLI that flags GraphQL resolver functions performing an
**N+1 query pattern** — a field resolver that, for each item in a parent
list, makes a separate async fetch/query call instead of batching via
[DataLoader](https://github.com/graphql/dataloader) (or an equivalent
batching mechanism).

Existing GraphQL tooling checks the *schema* for footguns (query depth
limits, introspection exposure). `graphqln1` checks the *resolver
implementation* itself, at the source level, for the missing-batching shape
that causes N+1 query storms in production. See [DETAILS.md](./DETAILS.md)
for the full gap analysis.

## Install

```bash
npm install --save-dev graphqln1
```

## Usage

```bash
npx graphqln1 "src/**/*.ts"
npx graphqln1 src/resolvers.ts --json
npx graphqln1 src/resolvers.ts --strict
```

Example output:

```
src/resolvers.ts
  4:14  error  GN001  User.posts: resolver calls "context.db.post.findMany(...)" using
  "parent"'s own identifier for every parent row, with no DataLoader or batching detected
  in this resolver or module. This runs once per parent row (N+1 queries) instead of
  batching. Use a DataLoader (module-scoped or created once per request in the GraphQL
  context) and call its .load(id) here instead.

graphqln1: analyzed 1 file(s), 1 blocker(s), 0 warning(s).
```

Exit codes: `0` clean, `1` a GN001 blocker was found (or a GN002 warning
under `--strict`), `2` usage error. Full flag reference in
[docs/USAGE.md](./docs/USAGE.md).

## What it detects

- **GN001** (blocker) — a field resolver makes a direct async fetch/query
  call keyed on the parent row's own identifier (`parent.id`, `root.userId`,
  etc.), with no DataLoader or `context.loaders.*.load(...)` batching
  detected in that resolver or module.
- **GN002** (warning) — a `new DataLoader(...)` is constructed *inside* a
  resolver function body, instead of once per request (GraphQL context) or
  at module scope — a common DataLoader misuse that defeats batching.

## Scope (v0.1)

`graphqln1` recognizes the standard graphql-js / Apollo Server "resolver
map" object literal shape:

```ts
const resolvers = {
  Query: { ... },
  User: {
    posts: (parent, args, context) => { ... },
  },
};
```

Class-based TypeGraphQL/NestJS `@Resolver()` / `@FieldResolver()` decorator
resolvers are **not** supported in v0.1 — see [DETAILS.md](./DETAILS.md)
for why, and what full support would require.

Parsing is done with [ts-morph](https://ts-morph.com/), a TypeScript
Compiler API wrapper, so `graphqln1` understands real TypeScript/JavaScript
syntax rather than regexing source text.

## License

MIT © 2026 Jay
