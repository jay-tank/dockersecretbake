import type { StripeEvent, Violation } from "./types.js";
import { checkCreditConservation } from "./rules/creditConservation.js";
import { checkProrationConservation } from "./rules/prorationConservation.js";
import { checkInvoiceTotal } from "./rules/invoiceTotal.js";

/**
 * Runs all v0.1 billing invariant checks over a sequence of Stripe webhook
 * events and returns every violation found. Returns an empty array if
 * everything is consistent.
 */
export function checkInvariants(events: StripeEvent[]): Violation[] {
  return [
    ...checkCreditConservation(events),
    ...checkProrationConservation(events),
    ...checkInvoiceTotal(events),
  ];
}
