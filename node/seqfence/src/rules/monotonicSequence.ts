import type { SequencedEvent, Violation } from "../types.js";

/**
 * Flags any event whose provider-issued `sequence` number is lower than
 * (or equal to) a `sequence` already seen for the same resource earlier in
 * the arrival order. This is the concrete "processed a stale event after a
 * newer one" risk: a handler that blindly applies each event's fields as
 * it arrives will silently overwrite a newer state with a stale one.
 *
 * Arrival order is the order the array is given in (or `receivedAt` when
 * present, ascending). Events without a `sequence` are ignored by this
 * rule (nothing to compare).
 */
export function checkMonotonicSequence(events: SequencedEvent[]): Violation[] {
  const violations: Violation[] = [];

  const arrivalOrdered = [...events].sort((a, b) => {
    const ra = a.receivedAt ?? events.indexOf(a);
    const rb = b.receivedAt ?? events.indexOf(b);
    return ra - rb;
  });

  const highestSeenByResource = new Map<string, { sequence: number; eventId: string }>();

  for (const event of arrivalOrdered) {
    if (event.sequence === undefined) continue;

    const highest = highestSeenByResource.get(event.resourceId);

    if (highest !== undefined && event.sequence <= highest.sequence) {
      violations.push({
        rule: "monotonic-sequence",
        message: `Resource ${event.resourceId}: event ${event.id} (sequence ${event.sequence}) arrived after event ${highest.eventId} (sequence ${highest.sequence}) — out-of-order or duplicate delivery risk.`,
        resourceId: event.resourceId,
        eventIds: [highest.eventId, event.id],
      });
      // Keep the highest sequence seen so far; don't regress it.
      continue;
    }

    highestSeenByResource.set(event.resourceId, { sequence: event.sequence, eventId: event.id });
  }

  return violations;
}
