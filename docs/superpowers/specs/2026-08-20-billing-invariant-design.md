# billing-invariant — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay (autonomous finalization per Jay's request), pending implementation plan

## Problem

Stripe's own tooling (test clocks) lets teams *simulate* subscription/proration
scenarios, but nothing *asserts* that the resulting billing math is actually
correct. Teams hand-roll this verification today, or don't verify it at all.
A concrete real incident was cited during research: a Stripe proration bug
silently destroyed gift-subscription credit across 14 redemptions. This is a
genuine, verified gap — distinct from the existing fintech utilities in the
catalog (`dupewise`, `graincheck`, `keyfence`), which are static Go
source-code linters; this package operates at runtime/test-time on actual
Stripe event JSON, not source code.

## Goal

Ship `billing-invariant` v0.1, a zero-dependency TypeScript library that
takes a sequence of Stripe event objects (as received from a webhook log or
produced by a Stripe test-clock-driven test run) and returns a list of
billing-invariant violations — usable directly in a CI test assertion or as
a lightweight runtime guard on a webhook handler.

## Scope (v0.1)

**In scope — three checks:**
- **Credit conservation** — a customer's account credit balance never
  decreases without a corresponding charge/debit event accounting for it.
  Directly matches the cited real incident.
- **Proration total conservation** — when a subscription plan change
  produces proration line items, they sum to the expected delta between old
  and new plan pricing for the remaining billing period.
- **Invoice total matches sum of line items** — an invoice's stated total
  equals the sum of its own line items. A simpler, broader arithmetic
  sanity check, cheap to implement, low false-positive risk.

**Explicitly out of scope for v0.1** (deferred, not silently missing):
- No-orphaned-negative-balance-line-item check — more subjective
  data-completeness check, deferred to v0.2.
- Any provider other than Stripe.
- Live Stripe API calls of any kind — this library only ever reads event
  objects the caller already has.

## Input shape

A sequence (array) of Stripe event objects in their native webhook JSON
shape — `invoice.created`/`invoice.updated`, `customer.subscription.updated`,
`credit_note.created`, `charge.succeeded`, etc. No transformation required:
this is exactly what a team already has from a webhook log or a test-clock
test run.

## API

```typescript
import { checkInvariants } from "billing-invariant";

const violations = checkInvariants(events);
// violations: Violation[] — empty array if everything is consistent

expect(violations).toHaveLength(0); // drop straight into a test assertion
```

```typescript
interface Violation {
  rule: "credit-conservation" | "proration-conservation" | "invoice-total-mismatch";
  message: string;
  eventIds: string[]; // the specific event(s) that violate the invariant
  expected: number;
  actual: number;
}
```

## Architecture

- **`types.ts`** — minimal local TypeScript interfaces for just the Stripe
  event fields each rule actually needs (not the full Stripe SDK type
  surface) — zero runtime dependency on the `stripe` package.
- **`rules/creditConservation.ts`** — walks events chronologically, tracks
  a running credit balance, flags any decrease not backed by a matching
  charge/debit event.
- **`rules/prorationConservation.ts`** — for each subscription-update event
  with proration line items, checks they sum to the expected delta.
- **`rules/invoiceTotal.ts`** — for each invoice event, checks
  `total === sum(line_items)`.
- **`checkInvariants.ts`** — the public entry point; runs all three rules
  over the event sequence and aggregates `Violation[]`.
- **`index.ts`** — public exports.

## Module format

Dual ESM + CJS build via a bundler (`tsup`), published with a
`package.json` "exports" map so both `import` and `require()` callers work
— removes an adoption barrier since many Jest/Node setups still default to
CJS.

## Testing

Fixture-based: `testdata/` holds recorded/synthetic Stripe event JSON files,
one set per rule (a clean sequence and a violating sequence each), plus one
fixture reproducing the shape of the cited real incident (credit
conservation violation across multiple redemption events). No live Stripe
API calls anywhere in the test suite — pure fixture-driven unit tests via
Vitest (or Jest — decided during implementation, whichever integrates more
simply with the dual ESM/CJS build).

## Package identity

- **Name:** `billing-invariant` (verified free on npm at design time,
  alongside 5 other candidates).
- **Ecosystem:** npm / Node.js / TypeScript.
- **License:** MIT.
- **Local path:** `packages/node/billing-invariant/`.

## Open items for the implementation plan

None — all decisions above were confirmed with Jay during brainstorming
(with the final few finalized directly per Jay's explicit request to stop
asking clarifying questions and proceed). Next step is `writing-plans`.
