# entitlementguard — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay (autonomous finalization), pending implementation plan

## Problem

Apple's App Store Server Notifications V2 and Google Play's Real-Time
Developer Notifications (RTDN) each publish a large, quirky matrix of
subscription-lifecycle notification types/subtypes (renewal, grace period,
downgrade, refund, price-increase-consent, etc.). Developers hand-roll
webhook handlers against this matrix and routinely miss a type or subtype,
silently breaking entitlement sync for some subset of users. Commercial
platforms (RevenueCat, etc.) solve the whole entitlement-sync problem as a
paid service; nothing lightweight and open checks a handler's *coverage*
against the documented matrix. Verified distinct from the existing
`hookseal`/`replayfence` reference utilities (those check generic webhook
signature/replay hygiene, not subscription-notification-domain coverage).

## Goal

Ship `entitlementguard` v0.1, a zero-dependency TypeScript library that
checks a caller-declared list of notification types/subtypes their handler
covers against the documented critical set for each platform, and flags
what's missing.

## Scope (v0.1)

**In scope:**
- A built-in, documented table of Apple App Store Server Notification V2's
  critical `notificationType` values (e.g. `DID_RENEW`, `EXPIRED`,
  `DID_FAIL_TO_RENEW`, `GRACE_PERIOD_EXPIRED`, `REFUND`,
  `PRICE_INCREASE`, `SUBSCRIBED`) and Google Play RTDN's equivalent
  `notificationType` codes.
- **EG001** (blocker): a critical notification type from the table is
  absent from the caller's declared coverage list.
- **EG002** (warn): a notification type that Apple's docs specify has
  meaningful subtypes (e.g. `DID_FAIL_TO_RENEW` with subtype
  `GRACE_PERIOD`) is covered at the type level but the caller's declared
  coverage doesn't distinguish the subtype.

**Explicitly out of scope for v0.1** (deferred, not silently missing):
- Parsing an actual handler's source code (switch/if-chain) to
  automatically extract what it covers — v0.1 takes the caller's
  **declared** coverage list as input (mirroring `billing-invariant`'s
  "operate on data the caller already has" pattern), since reliably
  extracting this from arbitrary handler code via AST is a much larger,
  fragile undertaking. A v0.2 could add an optional source-scanning mode.
- Payload-shape/schema validation of individual notifications.
- Any live App Store Connect / Google Play Console API integration.

## API

```typescript
import { checkCoverage } from "entitlementguard";

const gaps = checkCoverage({
  platform: "appstore", // or "play"
  handledTypes: ["DID_RENEW", "EXPIRED", "REFUND"],
  handledSubtypes: { DID_FAIL_TO_RENEW: [] }, // declares this type is handled but no subtypes distinguished
});
// gaps: Gap[] — empty if fully covered
```

```typescript
interface Gap {
  code: "EG001" | "EG002";
  platform: "appstore" | "play";
  notificationType: string;
  subtype?: string;
  message: string;
}
```

## Architecture

- `src/tables.ts` — the built-in critical-type/subtype tables for both
  platforms (a small, explicit, documented data module — the actual
  differentiator, since this domain knowledge is otherwise scattered
  across Apple/Google docs and forum threads).
- `src/checkCoverage.ts` — compares declared coverage against the tables,
  producing `Gap[]`.
- `src/index.ts` — public exports.

Dual ESM+CJS build via `tsup`, matching `billing-invariant`'s established
convention in this workspace. Zero runtime dependencies.

## Testing

Fixture-based unit tests (Vitest): a fully-covered case (no gaps), a
missing-critical-type case (EG001), a missing-subtype-distinction case
(EG002), and a platform-mismatch sanity check (Play types don't fire
against `platform: "appstore"` checks and vice versa).

## Package identity

- **Name:** `entitlementguard` (verified free on npm and under `jay-tank`
  on GitHub at design time, alongside `rtdnlint`/`iapguard`).
- **Ecosystem:** npm / Node.js / TypeScript.
- **License:** MIT.
- **Local path:** `packages/node/entitlementguard/`.
