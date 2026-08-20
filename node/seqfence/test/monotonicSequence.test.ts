import { describe, expect, it } from "vitest";
import { checkMonotonicSequence } from "../src/rules/monotonicSequence.js";
import type { SequencedEvent } from "../src/types.js";
import clean from "./fixtures/monotonic-clean.json" with { type: "json" };
import violation from "./fixtures/monotonic-violation.json" with { type: "json" };

describe("checkMonotonicSequence", () => {
  it("returns no violations for an empty sequence", () => {
    expect(checkMonotonicSequence([])).toEqual([]);
  });

  it("returns no violations when sequence numbers are non-decreasing per resource", () => {
    expect(checkMonotonicSequence(clean as SequencedEvent[])).toEqual([]);
  });

  it("flags an event with a sequence number lower than one already seen for the resource", () => {
    const violations = checkMonotonicSequence(violation as SequencedEvent[]);

    expect(violations).toHaveLength(1);
    expect(violations[0]).toMatchObject({
      rule: "monotonic-sequence",
      resourceId: "order_9",
      eventIds: ["evt_3", "evt_2"],
    });
  });

  it("ignores events without a sequence number", () => {
    const events: SequencedEvent[] = [
      { id: "evt_1", resourceId: "r1", type: "x" },
      { id: "evt_2", resourceId: "r1", type: "y" },
    ];
    expect(checkMonotonicSequence(events)).toEqual([]);
  });

  it("flags a duplicate/equal sequence number as a repeat-delivery risk", () => {
    const events: SequencedEvent[] = [
      { id: "evt_1", resourceId: "r1", type: "x", sequence: 5 },
      { id: "evt_2", resourceId: "r1", type: "x", sequence: 5 },
    ];
    expect(checkMonotonicSequence(events)).toHaveLength(1);
  });

  it("tracks resources independently", () => {
    const events: SequencedEvent[] = [
      { id: "evt_1", resourceId: "r1", type: "x", sequence: 5 },
      { id: "evt_2", resourceId: "r2", type: "x", sequence: 1 },
      { id: "evt_3", resourceId: "r1", type: "x", sequence: 6 },
    ];
    expect(checkMonotonicSequence(events)).toEqual([]);
  });

  it("respects receivedAt over array order when given", () => {
    const events: SequencedEvent[] = [
      { id: "evt_late", resourceId: "r1", type: "x", sequence: 1, receivedAt: 2 },
      { id: "evt_early", resourceId: "r1", type: "x", sequence: 2, receivedAt: 1 },
    ];
    // arrival order (by receivedAt): evt_early(seq2) then evt_late(seq1) -> violation
    const violations = checkMonotonicSequence(events);
    expect(violations).toHaveLength(1);
    expect(violations[0].eventIds).toEqual(["evt_early", "evt_late"]);
  });
});
