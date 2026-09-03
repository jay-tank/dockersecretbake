# untrustedcastgap

Static analyzer CLI that flags TypeScript code that parses **untrusted
JSON** — an HTTP `fetch`/`axios` response body, a webhook payload, an
Express `req.body`/`req.query`/`req.params`, or a raw `JSON.parse(...)` call
on an externally-sourced string — and then **immediately applies an `as
SomeType` type assertion to it, with no runtime validation anywhere in
between.**

`as` (and the legacy `<SomeType>value` syntax) is a **compile-time-only**
instruction to the type checker: "trust me, this is a `User`." It performs
**zero** runtime checking. If the actual payload differs — a missing field,
a wrong type, a malformed or malicious body — the code proceeds with a
value the type system *claims* is safe but isn't, which can crash, silently
produce `undefined` property accesses, or let an external caller inject an
unexpected shape that downstream code trusts implicitly. See
[DETAILS.md](./DETAILS.md) for the full gap analysis, including an honest
comparison against generic ESLint "no unsafe assertion" rules.

## Install

```bash
npm install --save-dev untrustedcastgap
```

## Usage

```bash
npx untrustedcastgap "src/**/*.ts"
npx untrustedcastgap src/handlers.ts --json
npx untrustedcastgap src/handlers.ts --strict
```

Example output:

```
src/handlers.ts
  6:16  error  UC001  Untrusted JSON source (res.json()) is cast "as User" with no runtime
  validation (zod .parse()/.safeParse(), io-ts .decode(), class-validator
  validate()/validateOrReject(), ajv, or a type-guard function) anywhere in the enclosing
  function. The `as` assertion is compile-time only — it performs no runtime check, so a
  differently-shaped payload will be trusted as-is.

untrustedcastgap: analyzed 1 file(s), 1 blocker(s), 0 warning(s).
```

Exit codes: `0` clean, `1` a UC001 blocker was found (or a UC002 warning
under `--strict`), `2` usage error. Full flag reference in
[docs/USAGE.md](./docs/USAGE.md).

## What it detects

- **UC001** (blocker) — an untrusted-JSON-source value is cast via
  `as`/`<T>` with **no** validation call detected anywhere in the enclosing
  function. The type assertion is the only "check" happening, and it does
  nothing at runtime.
- **UC002** (warning) — a validation-shaped call (zod, io-ts,
  class-validator, ajv, or a `isFoo`/`validateFoo`/`assertFoo`-named local
  function) **is** present somewhere in the function, but doesn't clearly
  flow into or precede the specific cast being flagged (e.g. it validates a
  *different* variable, or runs after the cast is already used). Lower
  confidence than UC001, but still worth a human glance.

`as const`, `as unknown`, and `as any` are **never** flagged — they don't
claim a specific external shape, so they're a different, unrelated pattern.

## The fix

Replace the assertion with actual runtime validation. With
[zod](https://zod.dev):

```ts
// Before — UC001: compiles fine, proves nothing at runtime.
async function loadUser(id: string): Promise<User> {
  const res = await fetch(`https://api.example.com/users/${id}`);
  const data = await res.json();
  return data as User; // <-- the type checker is satisfied; the runtime is not.
}

// After — clean.
import { z } from "zod";

const UserSchema = z.object({
  id: z.string(),
  email: z.string().email(),
  role: z.enum(["admin", "member"]),
});
type User = z.infer<typeof UserSchema>;

async function loadUser(id: string): Promise<User> {
  const res = await fetch(`https://api.example.com/users/${id}`);
  const data = await res.json();
  return UserSchema.parse(data); // throws on a shape mismatch, at the boundary.
}
```

## Scope (v0.1)

- Recognized untrusted-JSON sources: `<fetchOrAxiosResult>.json()`,
  `JSON.parse(...)`, and `req.body`/`req.query`/`req.params` inside a
  function whose first parameter looks like an Express request (named
  `req`/`request`, or typed `Request`).
- The validation check is **function-body-scoped**, not cross-file or
  cross-function dataflow — see [DETAILS.md](./DETAILS.md) for exactly what
  that does and doesn't catch.
- Parsing is done with [ts-morph](https://ts-morph.com/), a TypeScript
  Compiler API wrapper, so `untrustedcastgap` understands real
  TypeScript/JavaScript syntax rather than regexing source text.

## License

MIT © 2026 Jay
