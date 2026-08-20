import type { SequencedEvent, TransitionGraph, Violation } from "../types.js";

/**
 * Given a declared state-transition graph, flags any event whose type is
 * not a legal next state from the previous event's type for the same
 * resource, in arrival order. This catches the "shipped before paid"
 * class of ordering violation even when the provider gives no sequence
 * number at all — arrival order alone is enough, once the caller has
 * declared which transitions are legal.
 *
 * The first event seen for a resource is never flagged (there is no prior
 * state to violate).
 */
export function checkValidTransition(
  events: SequencedEvent[],
  transitions: TransitionGraph,
): Violation[] {
  const violations: Violation[] = [];

  const arrivalOrdered = [...events].sort((a, b) => {
    const ra = a.receivedAt ?? events.indexOf(a);
    const rb = b.receivedAt ?? events.indexOf(b);
    return ra - rb;
  });

  const lastEventByResource = new Map<string, SequencedEvent>();

  for (const event of arrivalOrdered) {
    const previous = lastEventByResource.get(event.resourceId);

    if (previous !== undefined) {
      const allowedNext = transitions[previous.type];
      if (allowedNext !== undefined && !allowedNext.includes(event.type)) {
        violations.push({
          rule: "invalid-transition",
          message: `Resource ${event.resourceId}: event ${event.id} (type "${event.type}") is not a valid transition from event ${previous.id} (type "${previous.type}"). Allowed next types: ${allowedNext.join(", ") || "(none)"}.`,
          resourceId: event.resourceId,
          eventIds: [previous.id, event.id],
        });
      }
    }

    lastEventByResource.set(event.resourceId, event);
  }

  return violations;
}
