# Usage

## Install

```bash
npm install --save-dev billing-invariant
```

## API

### `checkInvariants(events: StripeEvent[]): Violation[]`

Runs all three v0.1 rules over the given event sequence and returns every
violation found. Returns `[]` if everything is consistent.

```typescript
import { checkInvariants } from "billing-invariant";

const violations = checkInvariants(events);
```

### `Violation`

```typescript
interface Violation {
  rule: "credit-conservation" | "proration-conservation" | "invoice-total-mismatch";
  message: string;
  eventIds: string[]; // the specific event(s) that violate the invariant
  expected: number;
  actual: number;
}
```

### Individual rules

Each rule is also exported individually if you only want to run one:

```typescript
import {
  checkCreditConservation,
  checkProrationConservation,
  checkInvoiceTotal,
} from "billing-invariant";
```

- `checkCreditConservation(events)` — credit-balance decreases without a
  matching charge/debit event.
- `checkProrationConservation(events)` — proration line items on an
  invoice, grouped by shared `period`, where a group is missing its
  offsetting credit or charge side (or has no `period` to group by).
- `checkInvoiceTotal(events)` — invoice totals that don't match the sum of
  their line items.

## Input shape

`events` is an array of Stripe webhook event objects in their native
shape. Unknown event types are ignored by every rule, so it's safe to pass
a full unfiltered webhook log. See `src/types.ts` for the exact minimal
fields each rule reads.

### Credit conservation input

Needs `customer.balance_transaction.created` / `.updated` events (with
`customer`, `amount`, `ending_balance`) and, to justify a decrease,
`charge.succeeded` / `credit_note.created` events (with `customer`,
`amount`).

### Proration conservation input

Needs invoice events (same shape as invoice-total input) whose line items
include ones marked `proration: true`, each carrying a `period: { start,
end }` (Unix timestamps — a real, standard Stripe line-item field). Per
Stripe's own docs, a proration's period "starts when the proration was
calculated, and ends at the period end of the subscription" — so a real
Stripe plan-change proration produces a matched pair of proration line
items covering the identical window: a credit for unused old-plan time
and a charge for new-plan time. The rule groups proration items by exact
period window and requires both a credit (negative amount) and a charge
(positive amount) in each group. Invoices with no proration-marked line
items are skipped.

### Invoice total input

Needs `invoice.created` / `invoice.updated` / `invoice.finalized` /
`invoice.paid` events whose `data.object` carries `total` and
`lines.data[].amount`.

## CI usage pattern

```typescript
import { checkInvariants } from "billing-invariant";
import { loadWebhookLog } from "./test-helpers";

test("subscription upgrade test-clock run produces consistent billing", async () => {
  const events = await loadWebhookLog("upgrade-scenario.json");
  expect(checkInvariants(events)).toHaveLength(0);
});
```

See [examples/](../examples/) for a runnable sample.
