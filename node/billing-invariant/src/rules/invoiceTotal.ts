import type { StripeEvent, StripeInvoiceEvent, Violation } from "../types.js";

function isInvoiceEvent(event: StripeEvent): event is StripeInvoiceEvent {
  return (
    event.type === "invoice.created" ||
    event.type === "invoice.updated" ||
    event.type === "invoice.finalized" ||
    event.type === "invoice.paid"
  );
}

/**
 * Checks that every invoice event's stated `total` equals the sum of its
 * own line items' amounts.
 */
export function checkInvoiceTotal(events: StripeEvent[]): Violation[] {
  const violations: Violation[] = [];

  for (const event of events) {
    if (!isInvoiceEvent(event)) continue;

    const invoice = event.data.object;
    const lineItems = invoice.lines?.data ?? [];
    const sum = lineItems.reduce((acc, item) => acc + item.amount, 0);

    if (sum !== invoice.total) {
      violations.push({
        rule: "invoice-total-mismatch",
        message: `Invoice ${invoice.id} total (${invoice.total}) does not match sum of its ${lineItems.length} line item(s) (${sum}).`,
        eventIds: [event.id],
        expected: sum,
        actual: invoice.total,
      });
    }
  }

  return violations;
}
