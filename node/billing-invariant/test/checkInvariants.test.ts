import { describe, expect, it } from "vitest";
import { checkInvariants } from "../src/checkInvariants.js";
import type { StripeEvent } from "../src/types.js";
import creditViolation from "./fixtures/credit-violation.json" with { type: "json" };
import invoiceViolation from "./fixtures/invoice-total-violation.json" with { type: "json" };
import prorationViolation from "./fixtures/proration-violation.json" with { type: "json" };

describe("checkInvariants", () => {
  it("returns an empty array for an empty event sequence", () => {
    expect(checkInvariants([])).toEqual([]);
  });

  it("aggregates violations across all three rules", () => {
    const events = [
      ...(creditViolation as StripeEvent[]),
      ...(invoiceViolation as StripeEvent[]),
      ...(prorationViolation as StripeEvent[]),
    ];

    const violations = checkInvariants(events);

    expect(violations).toHaveLength(3);
    const rules = violations.map((v) => v.rule).sort();
    expect(rules).toEqual([
      "credit-conservation",
      "invoice-total-mismatch",
      "proration-conservation",
    ]);
  });
});
