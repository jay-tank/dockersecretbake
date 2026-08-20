# Design details

## The gap

Vitest/Jest tooling has plenty of coverage for *flaky* tests and for tests
that assert nothing (`flakesage`, `hollowtest` in this portfolio's reference
catalog — both Go, both about test *execution* behavior). Neither addresses
a different, quieter failure mode: a manual mock module that no longer
matches the *shape* of the real module it stands in for.

Searched and found no existing npm package that does this specific
comparison (runtime exported-shape diff between a real module and its
manual mock/test-double) as of 2026-08. Related tools exist but solve
adjacent problems:

- `jest-mock-extended`, `vitest-mock-extended` — generate/type mocks, don't
  detect drift between an existing mock and the real module.
- TypeScript structural typing catches *some* of this at compile time, but
  only for typed mocks written with the real interface in hand; a manual
  `__mocks__/foo.js` in JS, or a `vi.mock("./foo", () => ({...}))` factory,
  has no such guarantee, and even in TS, a factory object literal used with
  `vi.mock` is not force-checked against the real module's export type by
  default.

## Mechanism

The core is a pure function, `checkDrift(realExports, mockExports, options)`,
that:

1. Iterates real module keys; any key absent from the mock is
   `missing-export`.
2. For keys present in both, compares `typeof`. A disagreement (e.g. real
   became a function, mock stayed an object literal) is `type-mismatch`.
3. For keys that are functions in both, compares `Function.prototype.length`
   (declared parameter count before any default/rest params). A difference
   is `arity-mismatch`, unless the mock declares *fewer* parameters than the
   real function (`allowNarrowerArity`, on by default) — a stub that only
   uses a prefix of the real arguments is a normal, deliberate pattern and
   is not drift.
4. Iterates mock keys; any key absent from the real module is
   `stale-export` — the real module dropped or renamed it, but the mock
   kept lying about it existing.

Both arguments are plain "exports objects" (`import * as ns from "..."`),
so the library has zero opinion about how the modules were loaded — ESM,
CJS-with-interop, ts-node, tsx, whatever the caller's own toolchain already
produces. A small `loadModule()` helper (used by the CLI) wraps dynamic
`import()` for the common case of comparing two files by path.

## Why arity and typeof, not full value/type equality

Deep value equality would create constant false positives (mock return
values are supposed to differ from real ones — that's the point of a mock).
`typeof` and function arity are the two structural properties that (a) are
cheap and universal to compute at runtime without any type information, and
(b) actually predict "will code written against the mock break against the
real thing" — a caller written against a 1-arg mock will pass too few
arguments to a 2-arg real function, and code awaiting a promise from a mock
that only ever returned a plain object will break when the mock is swapped
for something matching the current real function.

## False-positive avoidance (see `test/checkDrift.test.ts`)

- Matching shapes with different *values* (e.g. different constant values,
  different mock return values) never trigger a finding — only shape
  (presence, typeof, arity) is compared.
- A mock with the ignore list correctly suppresses both missing- and
  stale-export findings for named exports (e.g. internal helpers not worth
  mocking, or type-only re-exports with no runtime shape).
- A mock accepting *fewer* parameters than the real function is allowed by
  default (`allowNarrowerArity: true`), matching the common "stub only uses
  what it needs" pattern; `allowNarrowerArity: false` is available for
  teams that want exact parity.
- Empty/empty module comparison returns no findings and does not throw.

## Scope for v0.1

Three checks (missing/stale export, type mismatch) plus arity mismatch as a
function-specific refinement — intentionally not attempting full
type-signature comparison (parameter types, return types), which would
require a TypeScript compiler API pass rather than a runtime exports-object
comparison, and is a larger, separate problem (closer to what `tsd` /
`expect-type` attempt, and a space already noted as crowded).
