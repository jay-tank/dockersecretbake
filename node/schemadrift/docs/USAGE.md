# Usage

## CLI

```sh
npx schemadrift check <file-or-dir> [more files/dirs...]
```

- Accepts individual `.ts`/`.tsx` files or directories (recursed,
  skipping `node_modules`, `dist`, and dot-directories).
- Exits `0` with a summary line when no drift is found.
- Exits `1` and prints a per-pair violation report when drift is found.
- Exits `2` on usage errors (no paths given, no `.ts` files found).

## Programmatic API

```ts
import { checkDrift } from "schemadrift";

const result = checkDrift([
  { fileName: "src/user.ts", text: fs.readFileSync("src/user.ts", "utf8") },
  { fileName: "src/types.ts", text: fs.readFileSync("src/types.ts", "utf8") },
]);

for (const report of result.reports) {
  console.log(report.schemaName, "<->", report.typeName);
  for (const violation of report.violations) {
    console.log(violation);
  }
}
```

Schema and type declarations may live in different files — pass every
file you want cross-referenced in one call; pairing only happens within
one `checkDrift` invocation's file set.

### `Violation` shapes

```ts
type Violation =
  | { kind: "missing-in-schema"; path: string; interfaceType: string }
  | { kind: "missing-in-interface"; path: string; schemaType: string }
  | { kind: "optional-mismatch"; path: string; schemaOptional: boolean; interfaceOptional: boolean }
  | { kind: "type-mismatch"; path: string; schemaType: string; interfaceType: string };
```

`path` is dot-separated for nested objects (e.g. `address.city`).

### Lower-level building blocks

`extractZodShape(expr)` and `extractInterfaceShape(decl)` (both exported)
convert a single TypeScript AST node into a `Shape`; `compareShapes(a, b)`
diffs two `Shape`s directly if you want to build your own pairing logic
instead of the name-convention scanner in `scanFile`/`pairUp`.

## Pairing convention

- Schema: `const FooSchema = z.object({ ... })` (must end in `Schema`).
- Type: `interface Foo { ... }` or `type Foo = { ... }`.
- Both must be structurally an object at the top level; only `z.object`
  schemas are scanned as pairing candidates in v0.1.

## Supported Zod builders (v0.1)

`z.string()`, `z.number()`, `z.boolean()`, `z.date()`, `z.bigint()`,
`z.any()`, `z.unknown()`, `z.literal()`, `z.enum([...])`, `z.array()`,
`z.union([...])`, `z.object({...})` (nested), plus chained
`.optional()`, `.nullable()`, `.nullish()`, `.default()`, `.catch()`,
`.describe()`, `.readonly()`, `.brand()`.

Not yet supported (parsed as `unresolved`, never reported as drift):
`.extend()`, `.merge()`, `.pick()`, `.omit()`, `z.record()`, `z.tuple()`,
`z.discriminatedUnion()`, `z.intersection()`, schemas referenced by
identifier rather than declared inline.
