import { describe, expect, it } from "vitest";
import { checkValidTransition } from "../src/rules/validTransition.js";
import type { SequencedEvent, TransitionGraph } from "../src/types.js";
import clean from "./fixtures/transition-clean.json" with { type: "json" };
import violation from "./fixtures/transition-violation.json" with { type: "json" };

const shipmentTransitions: TransitionGraph = {
  "shipment.created": ["shipment.out_for_delivery"],
  "shipment.out_for_delivery": ["shipment.delivered", "shipment.failed"],
  "shipment.delivered": [],
  "shipment.failed": [],
};

describe("checkValidTransition", () => {
  it("returns no violations for an empty sequence", () => {
    expect(checkValidTransition([], shipmentTransitions)).toEqual([]);
  });

  it("returns no violations for a sequence that follows the declared graph", () => {
    expect(checkValidTransition(clean as SequencedEvent[], shipmentTransitions)).toEqual([]);
  });

  it("flags a 'delivered' event arriving before 'out_for_delivery'", () => {
    const violations = checkValidTransition(violation as SequencedEvent[], shipmentTransitions);

    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "invalid-transition",
      resourceId: "shipment_1",
      eventIds: ["evt_a", "evt_b"],
    });
  });

  it("never flags the first event seen for a resource", () => {
    const events: SequencedEvent[] = [
      { id: "evt_1", resourceId: "r1", type: "shipment.delivered" },
    ];
    expect(checkValidTransition(events, shipmentTransitions)).toEqual([]);
  });

  it("does not restrict transitions from a type with no declared entry", () => {
    const events: SequencedEvent[] = [
      { id: "evt_1", resourceId: "r1", type: "shipment.unknown_type" },
      { id: "evt_2", resourceId: "r1", type: "shipment.delivered" },
    ];
    expect(checkValidTransition(events, shipmentTransitions)).toEqual([]);
  });

  it("tracks resources independently", () => {
    const events: SequencedEvent[] = [
      { id: "evt_1", resourceId: "r1", type: "shipment.created" },
      { id: "evt_2", resourceId: "r2", type: "shipment.delivered" },
      { id: "evt_3", resourceId: "r1", type: "shipment.out_for_delivery" },
    ];
    expect(checkValidTransition(events, shipmentTransitions)).toEqual([]);
  });
});
