# schemadrift — Design Details

## Problem

Most TypeScript codebases eventually end up with two descriptions of the
same data shape: a Zod schema (`UserSchema`) used to validate data at a
runtime boundary (an API route, a form, a queue message), and a
hand-written `interface`/`type` (`User`) used everywhere else in the
codebase because it predates the schema, or because `z.infer<>` wasn't
wired through that module. The two are supposed to describe the same
object. Nothing enforces that. A field gets added to the interface during
a refactor and nobody updates the schema; the schema gains a new required
field for a new API version and nobody updates the interface it was
copied from. TypeScript can't catch this — the interface is a compile-time
fiction with no link to the schema, and the schema is just runtime code as
far as `tsc` is concerned. Existing tools (`ts-to-zod`, `zod-to-ts`)
solve the *generation* problem (produce one from the other) but don't
solve the *detection* problem for a codebase that already has both
declared independently and needs its existing pairs checked for drift in
CI, without migrating either side to be generated from the other.

## Scope (v0.1)

`schemadrift` performs static structural analysis using the TypeScript
Compiler API — it never imports or executes the target codebase's zod
schemas or types.

1. **Pairing** (`findPairs.ts`) — scans a set of source files for
   top-level `const XSchema = z.object({...})` declarations and
   `interface X` / `type X = {...}` declarations, and pairs them by name
   convention (`XSchema` ↔ `X`, suffix configurable in future versions).
2. **Shape extraction** — `zodShape.ts` walks a Zod builder-call chain
   (`z.object`, `.optional()`, `.nullable()`, `.array()`, `z.enum`,
   `z.literal`, `z.union`, nested `z.object`) into a normalized `Shape`.
   `interfaceShape.ts` walks the equivalent TypeScript AST
   (`PropertySignature`, `ArrayTypeNode`, `UnionTypeNode`,
   `LiteralTypeNode`, nested `TypeLiteralNode`) into the same `Shape`
   representation.
3. **Comparison** (`compare.ts`) — structurally diffs the two shapes and
   reports every point of drift: a field present on one side only, an
   `optional`/required mismatch, or a primitive/literal type mismatch.
   An enum and an equivalent union-of-string-literals are treated as
   equivalent (this is the common case when one side is written as a
   union type rather than importing the schema's enum values).

Anything the parser can't resolve (a spread, an imported schema
reference, a computed property, a mapped type, etc.) is marked
`unresolved` and never produces a false positive — v0.1 only reports
drift it is structurally certain about.

## Non-goals for v0.1

- No cross-file schema composition (`.extend()`, `.merge()`, `.pick()`).
- No `z.record`, `z.tuple`, `z.discriminatedUnion`, `z.intersection`.
- No autofix. `schemadrift` reports; it does not rewrite either side.
- No config file yet — pairing is name-convention only (`FooSchema` ↔
  `Foo`).

## Architecture

- `shape.ts` — the shared `Shape` type both extractors produce.
- `zodShape.ts` / `interfaceShape.ts` — the two independent extractors.
- `compare.ts` — pure structural diff, no TS/Zod awareness at all.
- `findPairs.ts` — file scanning + name-based pairing.
- `checkDrift.ts` — orchestrates scan → pair → compare into a report.
- `cli.ts` — dependency-free directory walk (no glob lib) + report
  printing; exits 1 when drift is found, for CI use.
