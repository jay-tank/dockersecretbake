import { describe, expect, it } from "vitest";
import { checkProrationConservation } from "../src/rules/prorationConservation.js";
import type { StripeEvent } from "../src/types.js";
import clean from "./fixtures/proration-clean.json" with { type: "json" };
import violation from "./fixtures/proration-violation.json" with { type: "json" };

describe("checkProrationConservation", () => {
  it("returns no violations when proration line item periods are contiguous", () => {
    const violations = checkProrationConservation(clean as StripeEvent[]);
    expect(violations).toHaveLength(0);
  });

  it("flags an invoice whose proration line item periods have a gap", () => {
    const violations = checkProrationConservation(violation as StripeEvent[]);
    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "proration-conservation",
      eventIds: ["evt_inv_bad_1"],
    });
  });

  it("flags an invoice with a lone unmatched proration line item", () => {
    const events: StripeEvent[] = [
      {
        id: "evt_inv_lone",
        type: "invoice.finalized",
        created: 1,
        data: {
          object: {
            id: "in_lone",
            total: -2500,
            customer: "cus_x",
            lines: {
              data: [
                {
                  id: "il_lone",
                  amount: -2500,
                  proration: true,
                  period: { start: 1700000000, end: 1701000000 },
                },
              ],
            },
          },
        },
      },
    ];
    const violations = checkProrationConservation(events);
    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({ rule: "proration-conservation", eventIds: ["evt_inv_lone"] });
  });

  it("skips invoice events with no proration-marked line items", () => {
    const events: StripeEvent[] = [
      {
        id: "evt_inv_noop",
        type: "invoice.finalized",
        created: 1,
        data: {
          object: {
            id: "in_noop",
            total: 1000,
            customer: "cus_x",
            lines: { data: [{ id: "il_1", amount: 1000 }] },
          },
        },
      },
    ];
    expect(checkProrationConservation(events)).toHaveLength(0);
  });
});
