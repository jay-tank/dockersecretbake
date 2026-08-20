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
 * `proration: true`:
 *   1. A negative credit for the unused remaining time on the old plan,
 *      with `period` covering the change date through the old period end.
 *   2. A positive charge for the remaining time on the new plan, with
 *      `period` covering the same change-date-through-period-end window.
 *
 * Because both items describe the same span of time, their `period`
 * windows should be identical (or at minimum contiguous, with no gap and
 * no overlap). A gap means the customer was not billed for some time; an
 * overlap means the customer was billed twice for the same time. Either
 * is a real proration bug detectable purely from the invoice itself, with
 * no externally supplied "expected" value.
 */
export function checkProrationConservation(events: StripeEvent[]): Violation[] {
  const violations: Violation[] = [];

  for (const event of events) {
    if (!isInvoiceEvent(event)) continue;

    const invoice = event.data.object;
    const lineItems = invoice.lines?.data ?? [];
    const prorationItems = lineItems.filter((item) => item.proration === true);

    if (prorationItems.length === 0) continue;

    if (prorationItems.length === 1) {
      const item = prorationItems[0];
      violations.push({
        rule: "proration-conservation",
        message: `Invoice ${invoice.id} has a lone proration line item (${item.id}) with no matching pair; a plan-change proration should produce a matched credit/charge pair.`,
        eventIds: [event.id],
        expected: 2,
        actual: 1,
      });
      continue;
    }

    // Verify every item carries a period we can check.
    const missingPeriod = prorationItems.find((item) => !item.period);
    if (missingPeriod) {
      violations.push({
        rule: "proration-conservation",
        message: `Invoice ${invoice.id} proration line item ${missingPeriod.id} is missing a period, so continuity cannot be verified.`,
        eventIds: [event.id],
        expected: 1,
        actual: 0,
      });
      continue;
    }

    const gapOrOverlap = findGapOrOverlap(prorationItems);
    if (gapOrOverlap !== null) {
      violations.push({
        rule: "proration-conservation",
        message: `Invoice ${invoice.id} proration line items have a ${gapOrOverlap.kind} of ${gapOrOverlap.amount}s between periods (items ${gapOrOverlap.a} and ${gapOrOverlap.b}); proration periods should be contiguous with no gap or overlap.`,
        eventIds: [event.id],
        expected: 0,
        actual: gapOrOverlap.amount,
      });
    }
  }

  return violations;
}

/**
 * Checks whether the sorted set of proration-marked line items forms a
 * single contiguous span. Sorts by period.start and compares each
 * adjacent pair's boundary: `end` of the earlier item should equal
 * `start` of the later item. Returns the first gap/overlap found, or null
 * if the items are perfectly contiguous.
 */
function findGapOrOverlap(
  items: StripeInvoiceLineItem[],
): { kind: "gap" | "overlap"; amount: number; a: string; b: string } | null {
  const sorted = [...items].sort((a, b) => (a.period!.start ?? 0) - (b.period!.start ?? 0));

  for (let i = 0; i < sorted.length - 1; i++) {
    const earlier = sorted[i];
    const later = sorted[i + 1];
    const earlierEnd = earlier.period!.end;
    const laterStart = later.period!.start;

    if (earlierEnd !== laterStart) {
      const amount = Math.abs(laterStart - earlierEnd);
      const kind = laterStart > earlierEnd ? "gap" : "overlap";
      return { kind, amount, a: earlier.id, b: later.id };
    }
  }

  return null;
}
