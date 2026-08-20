# entitlementguard — API Reference

## `checkCoverage(input)`

```typescript
function checkCoverage(input: CheckCoverageInput): Gap[];
```

### `CheckCoverageInput`

```typescript
interface CheckCoverageInput {
  platform: "appstore" | "play";
  handledTypes: string[];
  handledSubtypes?: Record<string, string[]>;
}
```

- `platform` — which built-in critical-type table to check against:
  `"appstore"` for Apple App Store Server Notifications V2, `"play"` for
  Google Play RTDN.
- `handledTypes` — the `notificationType` values your handler covers, as
  documented strings (e.g. `"DID_RENEW"`, `"SUBSCRIPTION_RENEWED"`).
  Values not present in the built-in table for the given platform are
  ignored (not an error) — this is a coverage check, not a schema
  validator.
- `handledSubtypes` — optional. For any `notificationType` your handler
  distinguishes by subtype, map it to the array of subtype strings you
  handle. An entry mapping to `[]` is a valid, meaningful declaration:
  "this type is handled, but no subtype is distinguished" — which is
  exactly the condition EG002 checks for. Omit a type entirely (or omit
  `handledSubtypes` altogether) if you don't distinguish any subtype for
  it; the effect is the same as mapping it to `[]`.

### Return value: `Gap[]`

```typescript
interface Gap {
  code: "EG001" | "EG002";
  platform: "appstore" | "play";
  notificationType: string;
  subtype?: string;
  message: string;
}
```

- `code: "EG001"` — blocker. `notificationType` is a critical type for
  `platform` and is entirely absent from `handledTypes`. `subtype` is
  never set on an EG001 gap.
- `code: "EG002"` — warn. `notificationType` is present in `handledTypes`
  but has documented critical subtypes that aren't distinguished in
  `handledSubtypes`. `subtype` carries the pipe-joined list of the
  critical subtypes that should be considered (e.g. `"VOLUNTARY|BILLING_RETRY|PRICE_INCREASE|PRODUCT_NOT_FOR_SALE"`).

Returns `[]` when coverage is complete for the given platform.

## Built-in tables

`entitlementguard` does not export its tables as part of the public API
surface (`src/index.ts` exports only `checkCoverage` and its types) —
they're an internal implementation detail you don't need to read to use
the check. See [DETAILS.md](../DETAILS.md) for the full documented table
contents, sources, and the rationale for what's included/excluded.

## Typical integration pattern

Derive `handledTypes` / `handledSubtypes` from whatever your webhook
handler already branches on — a `switch` statement, a lookup object, or
a list you maintain by hand — and assert zero gaps in CI:

```typescript
import { checkCoverage } from "entitlementguard";
import { expect, test } from "vitest";

const handledTypes = ["DID_RENEW", "EXPIRED", "DID_FAIL_TO_RENEW", "REFUND", /* ... */];
const handledSubtypes = {
  DID_FAIL_TO_RENEW: ["GRACE_PERIOD"],
  EXPIRED: ["VOLUNTARY", "BILLING_RETRY", "PRICE_INCREASE", "PRODUCT_NOT_FOR_SALE"],
};

test("app store notification handler has full coverage", () => {
  const gaps = checkCoverage({ platform: "appstore", handledTypes, handledSubtypes });
  expect(gaps).toEqual([]);
});
```

If you want to fail CI only on blockers and merely warn on EG002:

```typescript
const gaps = checkCoverage({ platform: "appstore", handledTypes, handledSubtypes });
const blockers = gaps.filter((g) => g.code === "EG001");
expect(blockers).toEqual([]);
for (const warning of gaps.filter((g) => g.code === "EG002")) {
  console.warn(warning.message);
}
```
