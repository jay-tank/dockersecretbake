import { describe, expect, it } from "vitest";
import { checkCreditConservation } from "../src/rules/creditConservation.js";
import type { StripeEvent } from "../src/types.js";
import clean from "./fixtures/credit-clean.json" with { type: "json" };
import violation from "./fixtures/credit-violation.json" with { type: "json" };
import incident from "./fixtures/credit-incident-multi-redemption.json" with { type: "json" };

describe("checkCreditConservation", () => {
  it("returns no violations when a credit decrease is backed by a matching charge event", () => {
    const violations = checkCreditConservation(clean as StripeEvent[]);
    expect(violations).toHaveLength(0);
  });

  it("flags a credit balance decrease with no matching charge/debit event", () => {
    const violations = checkCreditConservation(violation as StripeEvent[]);
    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "credit-conservation",
      eventIds: ["evt_bal_2"],
      expected: 5000,
      actual: 3000,
    });
  });

  it("flags every unjustified decrease across multiple redemptions (real incident shape)", () => {
    const violations = checkCreditConservation(incident as StripeEvent[]);
    expect(violations).toHaveLength(3);
    expect(violations.map((v) => v.eventIds[0])).toEqual([
      "evt_gift_bal_1",
      "evt_gift_bal_2",
      "evt_gift_bal_3",
    ]);
  });
});
