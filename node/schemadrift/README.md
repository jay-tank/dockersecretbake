# schemadrift

Detects structural drift between a hand-written TypeScript
`interface`/`type` and its paired Zod schema, so the two never silently
disagree.

```ts
const UserSchema = z.object({
  id: z.string(),
  name: z.string(),
});

interface User {
  id: string;
  name: string;
  email: string; // added later — schema forgotten
}
```

`schemadrift` catches that `email` before it becomes a runtime surprise:
data that satisfies the type-checker but fails validation (or worse,
passes validation silently stripped of a field the rest of the code
assumes exists).

## Install

```sh
npm install --save-dev schemadrift
```

## CLI

```sh
npx schemadrift check src
```

Exits `1` and prints a report when drift is found — wire it into CI.

```
src/user.ts
  UserSchema <-> User
    - email: present in interface (string) but missing from schema
    - role: type mismatch — schema=enum(admin | member), interface=string

schemadrift: found drift in 1 of 1 schema/type pair(s).
```

## Programmatic API

```ts
import { checkDrift } from "schemadrift";

const result = checkDrift([{ fileName: "user.ts", text: sourceCode }]);
// result.reports: DriftReport[]
// result.pairsChecked: number
```

See [docs/USAGE.md](./docs/USAGE.md) for the full API and pairing rules,
and [DETAILS.md](./DETAILS.md) for design rationale and v0.1 scope.

## How pairing works

A schema named `FooSchema` is paired with a type named `Foo` (an
`interface` or a `type` alias) found anywhere in the set of files you
pass to `checkDrift`/the CLI. Only object schemas/types are supported in
v0.1.

## License

MIT
