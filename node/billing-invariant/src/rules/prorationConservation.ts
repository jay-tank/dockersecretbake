import type { StripeEvent, StripeSubscriptionEvent, Violation } from "../types.js";

function isSubscriptionEvent(event: StripeEvent): event is StripeSubscriptionEvent {
  return event.type === "customer.subscription.updated";
}

/**
 * For each subscription-update event that carries proration line items and
 * an expected proration delta, checks that the line items actually sum to
 * that expected delta. Events with no `proration_items` or no
 * `metadata.expected_proration_delta` are skipped — there is nothing to
 * check without an expectation to check against.
 */
export function checkProrationConservation(events: StripeEvent[]): Violation[] {
  const violations: Violation[] = [];

  for (const event of events) {
    if (!isSubscriptionEvent(event)) continue;

    const subscription = event.data.object;
    const prorationItems = subscription.proration_items;
    const expectedRaw = subscription.metadata?.expected_proration_delta;

    if (!prorationItems || expectedRaw === undefined) continue;

    const expected = Number(expectedRaw);
    const actual = prorationItems.reduce((acc, item) => acc + item.amount, 0);

    if (actual !== expected) {
      violations.push({
        rule: "proration-conservation",
        message: `Subscription ${subscription.id} proration line items sum to ${actual}, expected ${expected} for this plan change.`,
        eventIds: [event.id],
        expected,
        actual,
      });
    }
  }

  return violations;
}
