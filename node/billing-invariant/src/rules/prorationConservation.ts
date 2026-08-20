import type { StripeEvent, StripeInvoiceEvent, StripeInvoiceLineItem, Violation } from "../types.js";

function isInvoiceEvent(event: StripeEvent): event is StripeInvoiceEvent {
  return (
    event.type === "invoice.created" ||
    event.type === "invoice.updated" ||
    event.type === "invoice.finalized" ||
    event.type === "invoice.paid"
  );
}

/**
 * Real Stripe proration, when a subscription's plan changes mid-cycle,
 * produces a pair of line items on the resulting invoice, both marked
 * `proration: true`, that share the SAME `period` window:
 *
 *   "For prorations, the period starts when the proration was calculated,
 *   and ends at the period end of the subscription."
 *   (https://docs.stripe.com/billing/scripts/stripe-authored/proration)
 *
 * Stripe's own worked example: a customer on a $30/mo plan upgrades to
 * $60/mo on day 11 of a 30-day cycle. The invoice gets:
 *   - Credit (old plan): -$20.00 for the remaining 20 days
 *   - Charge (new plan): +$40.00 for the SAME remaining 20 days
 *
 * Both items cover the identical period window; only the sign/rate
 * differs. So the correct invariant is a structural pairing check, not a
 * period-continuity/gap-overlap check: group proration line items by
 * their exact period window, and within each group require both a
 * negative (credit) and a positive (charge) item. A one-sided group
 * (all credits or all charges for a given window) indicates a proration
 * bug - e.g. the customer was charged for the new plan but never
 * credited for the old one, or vice versa.
 *
 * A proration item with no `period` at all can't be grouped, so it is
 * flagged as unverifiable on its own.
 */
export function checkProrationConservation(events: StripeEvent[]): Violation[] {
  const violations: Violation[] = [];

  for (const event of events) {
    if (!isInvoiceEvent(event)) continue;

    const invoice = event.data.object;
    const lineItems = invoice.lines?.data ?? [];
    const prorationItems = lineItems.filter((item) => item.proration === true);

    if (prorationItems.length === 0) continue;

    const withPeriod: StripeInvoiceLineItem[] = [];

    for (const item of prorationItems) {
      if (!item.period) {
        violations.push({
          rule: "proration-conservation",
          message: `Invoice ${invoice.id} proration line item ${item.id} is missing a period, so it cannot be paired with an offsetting credit/charge.`,
          eventIds: [event.id],
          expected: 1,
          actual: 0,
        });
        continue;
      }
      withPeriod.push(item);
    }

    // Group items sharing the identical period window.
    const groups = new Map<string, StripeInvoiceLineItem[]>();
    for (const item of withPeriod) {
      const key = `${item.period!.start}-${item.period!.end}`;
      const group = groups.get(key);
      if (group) {
        group.push(item);
      } else {
        groups.set(key, [item]);
      }
    }

    for (const [key, group] of groups) {
      const hasCredit = group.some((item) => item.amount < 0);
      const hasCharge = group.some((item) => item.amount > 0);

      if (hasCredit && hasCharge) continue;

      const [start, end] = key.split("-");
      const side = hasCredit ? "credit" : "charge";
      const missing = hasCredit ? "charge" : "credit";
      violations.push({
        rule: "proration-conservation",
        message: `Invoice ${invoice.id} has a one-sided proration adjustment for period ${start}-${end}: only a ${side} was found with no offsetting ${missing}; expected both a credit and a charge for a plan-change proration.`,
        eventIds: [event.id],
        expected: 2,
        actual: group.length,
      });
    }
  }

  return violations;
}
