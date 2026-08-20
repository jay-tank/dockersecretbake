import { describe, expect, it } from "vitest";
import { checkSequence } from "../src/checkSequence.js";
import type { SequencedEvent, TransitionGraph } from "../src/types.js";
import monotonicViolation from "./fixtures/monotonic-violation.json" with { type: "json" };
import transitionViolation from "./fixtures/transition-violation.json" with { type: "json" };

const shipmentTransitions: TransitionGraph = {
  "shipment.created": ["shipment.out_for_delivery"],
  "shipment.out_for_delivery": ["shipment.delivered", "shipment.failed"],
  "shipment.delivered": [],
  "shipment.failed": [],
};

describe("checkSequence", () => {
  it("returns an empty array for an empty event sequence", () => {
    expect(checkSequence([])).toEqual([]);
  });

  it("runs the monotonic-sequence rule by default", () => {
    const violations = checkSequence(monotonicViolation as SequencedEvent[]);
    expect(violations).toHaveLength(1);
    expect(violations[0].rule).toBe("monotonic-sequence");
  });

  it("skips the transition rule when no transitions are given", () => {
    const violations = checkSequence(transitionViolation as SequencedEvent[]);
    expect(violations).toEqual([]);
  });

  it("runs the transition rule when transitions are given", () => {
    const violations = checkSequence(transitionViolation as SequencedEvent[], {
      transitions: shipmentTransitions,
    });
    expect(violations).toHaveLength(1);
    expect(violations[0].rule).toBe("invalid-transition");
  });

  it("aggregates violations across both rules", () => {
    const events = [
      ...(monotonicViolation as SequencedEvent[]),
      ...(transitionViolation as SequencedEvent[]),
    ];
    const violations = checkSequence(events, { transitions: shipmentTransitions });
    const rules = violations.map((v) => v.rule).sort();
    expect(rules).toEqual(["invalid-transition", "monotonic-sequence"]);
  });
});
