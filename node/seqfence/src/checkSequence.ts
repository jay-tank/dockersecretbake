import type { CheckSequenceOptions, SequencedEvent, Violation } from "./types.js";
import { checkMonotonicSequence } from "./rules/monotonicSequence.js";
import { checkValidTransition } from "./rules/validTransition.js";

/**
 * Runs all v0.1 seqfence checks over a sequence of captured webhook events
 * and returns every out-of-order-processing-risk violation found. Returns
 * an empty array if the sequence is safe to process in arrival order.
 */
export function checkSequence(
  events: SequencedEvent[],
  options: CheckSequenceOptions = {},
): Violation[] {
  const violations: Violation[] = [...checkMonotonicSequence(events)];

  if (options.transitions !== undefined) {
    violations.push(...checkValidTransition(events, options.transitions));
  }

  return violations;
}
