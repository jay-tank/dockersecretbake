# Usage

## Library API

```ts
import { checkDrift, type DriftFinding } from "mockdrift";

const findings: DriftFinding[] = checkDrift(realExports, mockExports, {
  ignore: ["SomeTypeOnlyExport"],
  allowNarrowerArity: true, // default
});
```

`checkDrift(realExports, mockExports, options?)`

- `realExports` / `mockExports`: plain objects, typically obtained via
  `import * as ns from "..."`.
- `options.ignore`: export names to skip entirely (both directions).
- `options.allowNarrowerArity` (default `true`): when `false`, requires the
  mock function's parameter count to exactly match the real function's.

Returns `DriftFinding[]`:

```ts
interface DriftFinding {
  kind: "missing-export" | "stale-export" | "type-mismatch" | "arity-mismatch";
  exportName: string;
  message: string;
  realType?: string;
  mockType?: string;
  realArity?: number;
  mockArity?: number;
}
```

## Wiring into a test suite

```ts
// mockdrift.test.ts
import { describe, it, expect } from "vitest";
import { checkDrift } from "mockdrift";
import * as real from "../src/paymentGateway.js";
import * as mock from "../__mocks__/paymentGateway.js";

describe("paymentGateway mock", () => {
  it("has not drifted from the real module", () => {
    expect(checkDrift(real, mock)).toEqual([]);
  });
});
```

This becomes a normal CI-enforced test: a `vi.mock`/manual-mock and its real
module falling out of shape sync now fails the build immediately instead of
producing tests that pass while asserting against a stale contract.

## CLI

```sh
npx mockdrift <real-module-path> <mock-module-path> [--ignore a,b,c] [--strict-arity]
```

- Paths are resolved relative to the current working directory and loaded
  via dynamic `import()`, so both `.js`/`.mjs` files and any path your
  Node/loader setup can already resolve (e.g. via `tsx`) work.
- `--ignore a,b,c`: comma-separated export names to skip.
- `--strict-arity`: require exact arity match instead of allowing a
  narrower mock.
- Exit code `0` when no drift is found, `1` when drift is found, `2` on
  usage/loading errors.

Example:

```sh
$ npx mockdrift src/userService.js __mocks__/userService.js
mockdrift: 2 drift finding(s) between src/userService.js and __mocks__/userService.js
  [missing-export] real module exports "deleteUser" but the mock does not — tests using the mock get no coverage for it
  [arity-mismatch] "getUser" takes 2 parameter(s) in the real module but 1 in the mock
```

## Loading modules programmatically

```ts
import { loadModule, checkDrift } from "mockdrift";

const real = await loadModule("src/userService.js");
const mock = await loadModule("__mocks__/userService.js");
const findings = checkDrift(real, mock);
```
