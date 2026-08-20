# mockdrift

Detects when a manual mock / test-double module has drifted from the real
module's actual exported shape.

Manual mocks (Jest `__mocks__/*.js`, `vi.mock()` factories, hand-rolled test
doubles) are copies of a module's shape, frozen at the moment someone wrote
them. When the real module changes — a function gains a parameter, an export
is renamed or removed — nothing forces the mock to change with it. Tests keep
passing against the stale mock while the real integration is silently broken.

`mockdrift` compares the two exports objects at runtime and reports:

- **missing-export** — the real module exports something the mock doesn't
- **stale-export** — the mock exports something the real module no longer does
- **type-mismatch** — same export name, but one is a function and the other isn't
- **arity-mismatch** — both are functions, but the real one now takes a
  different number of parameters than the mock accepts

## Install

```sh
npm install --save-dev mockdrift
```

## Usage

```ts
import { checkDrift } from "mockdrift";
import * as real from "../src/userService.js";
import * as mock from "../__mocks__/userService.js";

const findings = checkDrift(real, mock);
if (findings.length > 0) {
  throw new Error(
    findings.map((f) => `[${f.kind}] ${f.message}`).join("\n"),
  );
}
```

Drop that into a `describe.each`/`it` block or a standalone test file and it
becomes a CI gate: any drift between a mock and its real module fails the
build instead of silently rotting.

CLI:

```sh
npx mockdrift src/userService.js __mocks__/userService.js
```

See [docs/USAGE.md](./docs/USAGE.md) for the full API and CLI reference, and
[DETAILS.md](./DETAILS.md) for the mechanism and design rationale.

## License

MIT
