# entitlementguard — Design Details

## Problem

Apple's App Store Server Notifications V2 and Google Play's Real-Time
Developer Notifications (RTDN) each publish a large, quirky matrix of
subscription-lifecycle notification types/subtypes (renewal, grace period,
downgrade, refund, price-increase consent, etc.). Developers hand-roll
webhook handlers against this matrix and routinely miss a type or
subtype, silently breaking entitlement sync for some subset of users.
Commercial platforms (RevenueCat, etc.) solve the whole entitlement-sync
problem as a paid service; nothing lightweight and open checks a
handler's *coverage* against the documented matrix.

## Scope (v0.1)

Two checks, both implemented in `checkCoverage.ts` against the tables in
`tables.ts`:

1. **EG001** (blocker) — a `notificationType` in the platform's
   critical-type table is not present in the caller's `handledTypes`.
2. **EG002** (warn) — a `notificationType` that is present in
   `handledTypes` and has one or more documented critical subtypes, but
   none of those subtypes appear in `handledSubtypes[notificationType]`.
   An entry of `handledSubtypes[type] = []` is a valid, explicit
   declaration of "handled at the type level, no subtype split" — exactly
   the case EG002 exists to flag.

`checkCoverage` takes the caller's **declared** coverage as input (a list
they already have, or can derive from a few lines inspecting their own
switch/if-chain), mirroring `billing-invariant`'s "operate on data the
caller already has" pattern. It never parses handler source code via AST
and never calls a live App Store Connect / Google Play Console API.

## Notification tables — sources and rationale

### Apple App Store Server Notifications V2

- `notificationType` enum: https://developer.apple.com/documentation/appstoreservernotifications/notificationtype
- `subtype` enum: https://developer.apple.com/documentation/appstoreservernotifications/subtype

`APPSTORE_CRITICAL_TYPES` in `src/tables.ts` includes every
`notificationType` whose absence from a handler would directly cause a
stale entitlement or a missed compliance-relevant state: `DID_RENEW`,
`EXPIRED`, `DID_FAIL_TO_RENEW`, `GRACE_PERIOD_EXPIRED`, `REFUND`,
`REFUND_REVERSED`, `PRICE_INCREASE`, `SUBSCRIBED`,
`DID_CHANGE_RENEWAL_STATUS`, `DID_CHANGE_RENEWAL_PREF`, `REVOKE`,
`OFFER_REDEEMED`, `CONSUMPTION_REQUEST`.

Deliberately excluded from the critical table (present in Apple's docs
but out of this package's entitlement-sync scope):

- `TEST` — a synthetic notification requested via the App Store Server
  API for connectivity testing; carries no entitlement state.
- `EXTERNAL_PURCHASE_TOKEN` — belongs to the external purchase link
  program, not the standard subscription/IAP entitlement flow.
- `METADATA_UPDATE`, `MIGRATION`, `PRICE_CHANGE` — Advanced Commerce API
  notifications, a distinct API surface from the standard subscription
  matrix this v0.1 targets.
- `RESCIND_CONSENT` — parental-consent withdrawal for a child's app
  usage; not itself an entitlement-state transition for the purchasing
  account.
- `ONE_TIME_CHARGE` — consumable/non-consumable/non-renewing-subscription
  purchases; out of scope because this package targets the
  auto-renewable-subscription lifecycle matrix specifically.
- `RENEWAL_EXTENDED`, `RENEWAL_EXTENSION` — App Store-initiated renewal
  date extensions (e.g. for service outages); informational rather than
  an entitlement gap a handler is likely to silently mishandle.

Subtype-to-type mapping in `APPSTORE_CRITICAL_TYPES` (which subtypes are
"critical" i.e. worth distinguishing) and the full known-subtype list in
`APPSTORE_KNOWN_SUBTYPES` were cross-checked against Apple's documented
per-type mappings, e.g.:

- `DID_RENEW` → `BILLING_RECOVERY` (renewal after a prior billing
  failure — a materially different case than an ordinary renewal).
- `EXPIRED` → `VOLUNTARY`, `BILLING_RETRY`, `PRICE_INCREASE`,
  `PRODUCT_NOT_FOR_SALE` (why the subscription lapsed; each implies
  different win-back / compliance handling).
- `DID_FAIL_TO_RENEW` → `GRACE_PERIOD` (whether the app should keep
  granting access during the billing retry window).
- `PRICE_INCREASE` → `PENDING`, `ACCEPTED` (consent-tracking relevant
  distinction for certain price increases).
- `SUBSCRIBED` → `INITIAL_BUY`, `RESUBSCRIBE`.
- `DID_CHANGE_RENEWAL_STATUS` → `AUTO_RENEW_ENABLED`,
  `AUTO_RENEW_DISABLED`.
- `DID_CHANGE_RENEWAL_PREF` → `UPGRADE`, `DOWNGRADE`.
- `OFFER_REDEEMED` → `INITIAL_BUY`, `RESUBSCRIBE`, `UPGRADE`,
  `DOWNGRADE`.
- `GRACE_PERIOD_EXPIRED`, `REFUND`, `REFUND_REVERSED`, `REVOKE`,
  `CONSUMPTION_REQUEST` carry no documented subtype — EG002 can never
  fire for these types.

Subtypes documented for out-of-scope types (`EXTERNAL_PURCHASE_TOKEN`'s
`CREATED`/`ACTIVE_TOKEN_REMINDER`/`UNREPORTED`, and
`RENEWAL_EXTENSION`'s `SUMMARY`/`FAILURE`) are included in
`APPSTORE_KNOWN_SUBTYPES` for reference completeness but do not appear as
keys in `APPSTORE_CRITICAL_TYPES`.

### Google Play RTDN

- RTDN reference (`SubscriptionNotification.notificationType`):
  https://developer.android.com/google/play/billing/rtdn-reference

Google's RTDN payload sends `notificationType` as a **numeric** code, not
a symbolic string. `PLAY_CRITICAL_TYPES` in `src/tables.ts` uses the
symbolic name (e.g. `"SUBSCRIPTION_RENEWED"`) as the string value for
developer ergonomics — callers translate their integration's numeric
code to Google's own documented symbolic name (each entry in the table
carries an inline comment with its numeric code) before calling
`checkCoverage`. This mirrors how most `google-play-billing` client
libraries already expose the value.

`PLAY_CRITICAL_TYPES` includes: `SUBSCRIPTION_RECOVERED` (1),
`SUBSCRIPTION_RENEWED` (2), `SUBSCRIPTION_CANCELED` (3),
`SUBSCRIPTION_PURCHASED` (4), `SUBSCRIPTION_ON_HOLD` (5),
`SUBSCRIPTION_IN_GRACE_PERIOD` (6), `SUBSCRIPTION_RESTARTED` (7),
`SUBSCRIPTION_DEFERRED` (9), `SUBSCRIPTION_PAUSED` (10),
`SUBSCRIPTION_PAUSE_SCHEDULE_CHANGED` (11), `SUBSCRIPTION_REVOKED` (12),
`SUBSCRIPTION_EXPIRED` (13).

Deliberately excluded:

- `SUBSCRIPTION_PRICE_CHANGE_CONFIRMED` (8) — Google's own docs mark this
  **deprecated**.
- `SUBSCRIPTION_PRICE_CHANGE_UPDATED` (19),
  `SUBSCRIPTION_PRICE_STEP_UP_CONSENT_UPDATED` (22) — its non-deprecated
  successors, informational about pricing-consent state rather than a
  direct entitlement-grant/revoke transition the way the included types
  are.
- `SUBSCRIPTION_ITEMS_CHANGED` (17), `SUBSCRIPTION_CANCELLATION_SCHEDULED`
  (18), `SUBSCRIPTION_PENDING_PURCHASE_CANCELED` (20) — narrower,
  bundle/installment-specific notifications outside this v0.1's
  general-entitlement-sync scope.

**Play has no documented subtype field or concept at all** — RTDN's
`SubscriptionNotification` carries only `notificationType`, `purchaseToken`,
and `subscriptionId`. Every entry in `PLAY_CRITICAL_TYPES` therefore maps
to an empty subtype array, and **EG002 can never fire for
`platform: "play"`** — confirmed by the `checkCoverage.test.ts` "never
produces EG002 for Play" test.

## Types

`src/checkCoverage.ts` defines `CheckCoverageInput` and `Gap` directly —
no dependency on Apple's or Google's own SDK/type packages. `src/tables.ts`
defines the data tables as plain `Record<string, string[]>` maps, kept
separate from the comparison logic so the tables can be inspected,
tested, or extended independently.

## Module format

Dual ESM + CJS build via `tsup`, with `package.json`'s `exports` map
covering both `import` and `require()`, and separate `.d.ts` (ESM) /
`.d.cts` (CJS) declaration files — the same convention established by
`billing-invariant`.

Note: `tsup`'s bundled `dts: true` option depends on `rollup-plugin-dts`,
which is incompatible with TypeScript 7's compiler API at the time this
package was built (same issue `billing-invariant` hit). Declarations are
instead generated by running `tsc --emitDeclarationOnly` as a second
build step and copying the ESM declaration file to `.d.cts` for CJS
consumers (see `package.json`'s `build` script).

## Testing

Fixture-free, table-driven Vitest suite in `test/checkCoverage.test.ts`:
a fully-covered case (no gaps) for each platform, a missing-critical-type
case (EG001) for each platform, a missing-subtype-distinction case
(EG002, App Store only, since Play has none), a check that types with no
documented subtypes never produce EG002, and platform-mismatch sanity
checks (Play type names credited against an `appstore` check, and vice
versa, still report every real critical type as missing). No live Apple
or Google API calls anywhere in the test suite.

## Explicitly out of scope for v0.1

- Automatic extraction of a handler's covered types/subtypes from its
  source code (AST-based scanning) — a v0.2 candidate.
- Payload-shape/schema validation of individual notifications.
- Any live App Store Connect / Google Play Console API integration.

## Package identity

- **Name:** `entitlementguard`.
- **Ecosystem:** npm / Node.js / TypeScript.
- **License:** MIT.
- **Local path:** `packages/node/entitlementguard/`.
