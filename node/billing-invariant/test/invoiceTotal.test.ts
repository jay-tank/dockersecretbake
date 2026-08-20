import { describe, expect, it } from "vitest";
import { checkInvoiceTotal } from "../src/rules/invoiceTotal.js";
import type { StripeEvent } from "../src/types.js";
import clean from "./fixtures/invoice-total-clean.json" with { type: "json" };
import violation from "./fixtures/invoice-total-violation.json" with { type: "json" };

describe("checkInvoiceTotal", () => {
  it("returns no violations for an invoice whose total matches its line items", () => {
    const violations = checkInvoiceTotal(clean as StripeEvent[]);
    expect(violations).toHaveLength(0);
  });

  it("flags an invoice whose total does not match the sum of its line items", () => {
    const violations = checkInvoiceTotal(violation as StripeEvent[]);
    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "invoice-total-mismatch",
      eventIds: ["evt_inv_bad_1"],
      expected: 3000,
      actual: 3500,
    });
  });

  it("ignores unrelated event types", () => {
    const events: StripeEvent[] = [
      { id: "evt_x", type: "some.other.event", created: 1, data: { object: {} } },
    ];
    expect(checkInvoiceTotal(events)).toHaveLength(0);
  });
});
