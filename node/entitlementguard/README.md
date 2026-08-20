# entitlementguard

[![CI](https://github.com/jay-tank/entitlementguard/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/entitlementguard/actions/workflows/ci.yml)
[![npm version](https://img.shields.io/npm/v/entitlementguard.svg)](https://www.npmjs.com/package/entitlementguard)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Checks that your App Store / Google Play subscription-notification handler
actually covers the documented notification matrix — **before** a missed
type or subtype silently breaks entitlement sync for some subset of users.

Apple's App Store Server Notifications V2 and Google Play's Real-Time
Developer Notifications (RTDN) each publish a large, quirky matrix of
subscription-lifecycle events (renewal, grace period, downgrade, refund,
price-increase consent, and more). Handlers are hand-rolled against this
matrix and routinely miss a type or a subtype. This package doesn't
process notifications — it checks the coverage you *declare* your handler
has against a built-in, documented table of what actually matters.

## Quick start

```bash
npm install --save-dev entitlementguard
```

```typescript
import { checkCoverage } from "entitlementguard";

const gaps = checkCoverage({
  platform: "appstore", // or "play"
  handledTypes: ["DID_RENEW", "EXPIRED", "REFUND"],
  handledSubtypes: { DID_FAIL_TO_RENEW: [] }, // handled at type level, no subtype split
});

console.log(gaps);
```

```
[
  {
    code: 'EG001',
    platform: 'appstore',
    notificationType: 'DID_FAIL_TO_RENEW',
    message: 'Critical App Store notification type "DID_FAIL_TO_RENEW" is not present in handledTypes.'
  },
  ...
]
```

Drop it straight into a test assertion:

```typescript
expect(checkCoverage({ platform: "appstore", handledTypes, handledSubtypes })).toHaveLength(0);
```

## What it checks (v0.1)

- **EG001** (blocker) — a critical `notificationType` from the built-in
  table is absent from your declared `handledTypes` for the given
  platform.
- **EG002** (warn) — a `notificationType` that Apple's docs specify has
  meaningful subtypes (e.g. `DID_FAIL_TO_RENEW` with subtype
  `GRACE_PERIOD`) is present in `handledTypes`, but none of its critical
  subtypes are distinguished in `handledSubtypes`. Google Play RTDN
  documents no subtype field at all, so EG002 never fires for
  `platform: "play"`.

This is a **declared-coverage** check, not source-code analysis: you tell
it what your handler covers (a list you already have, or can derive from
your switch/if-chain in a few lines), and it tells you what's missing
against the documented matrix. It never calls the App Store Connect or
Google Play Console APIs, and never parses your handler's source.

## Module format

Ships as dual ESM + CJS with full TypeScript types for both:

```typescript
import { checkCoverage } from "entitlementguard"; // ESM
```

```js
const { checkCoverage } = require("entitlementguard"); // CJS
```

## v0.1 scope

- Declared-coverage checking only (two checks, above), for Apple App
  Store Server Notifications V2 and Google Play RTDN.
- Not yet covered: automatic extraction of handled types from your
  handler's source code (v0.2 candidate), payload-shape/schema
  validation, any live App Store Connect / Google Play Console API
  integration.

See [DETAILS.md](DETAILS.md) for the full design, sources for the
notification tables, and [docs/USAGE.md](docs/USAGE.md) for the complete
API reference.

## Examples

See [examples/](examples/) for a sample handler-coverage declaration and
a CI test-assertion usage pattern.

## License

MIT
