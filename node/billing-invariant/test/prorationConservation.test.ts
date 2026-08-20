import { describe, expect, it } from "vitest";
import { checkProrationConservation } from "../src/rules/prorationConservation.js";
import type { StripeEvent } from "../src/types.js";
import clean from "./fixtures/proration-clean.json" with { type: "json" };
import violation from "./fixtures/proration-violation.json" with { type: "json" };

describe("checkProrationConservation", () => {
  it("returns no violations when proration line items sum to the expected delta", () => {
    const violations = checkProrationConservation(clean as StripeEvent[]);
    expect(violations).toHaveLength(0);
  });

  it("flags a subscription update whose proration items don't sum to the expected delta", () => {
    const violations = checkProrationConservation(violation as StripeEvent[]);
    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "proration-conservation",
      eventIds: ["evt_sub_bad_1"],
      expected: -1500,
      actual: -2000,
    });
  });

  it("skips subscription events with no proration items or no expectation", () => {
    const events: StripeEvent[] = [
      {
        id: "evt_sub_noop",
        type: "customer.subscription.updated",
        created: 1,
        data: { object: { id: "sub_noop", customer: "cus_x" } },
      },
    ];
    expect(checkProrationConservation(events)).toHaveLength(0);
  });
});
