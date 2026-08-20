/**
 * A single captured webhook event, in the minimal shape seqfence needs.
 * This is intentionally provider-agnostic: seqfence doesn't parse any
 * specific webhook provider's payload shape. Callers map their own
 * webhook log into this shape.
 */
export interface SequencedEvent {
  /** The id of the resource this event is about (e.g. an order id, a subscription id). Events are grouped and ordered per resource. */
  resourceId: string;
  /** The event type (e.g. "order.paid", "shipment.delivered"). */
  type: string;
  /**
   * A provider-issued monotonic sequence number for this event, if the
   * provider supplies one (Stripe/GitHub-style). When present, used by
   * the monotonic-sequence rule instead of receive order.
   */
  sequence?: number;
  /** Opaque identifier for this event, used only in violation reporting. */
  id: string;
  /**
   * The order this event was actually received/processed in. If omitted,
   * array index is used. Required to be unique and used only to establish
   * "arrival order" for the transition rule when no `sequence` is given.
   */
  receivedAt?: number;
}

export interface Violation {
  rule: "monotonic-sequence" | "invalid-transition";
  message: string;
  resourceId: string;
  eventIds: string[];
}

/**
 * A declared state-transition graph: maps an event type to the set of
 * event types that may legally follow it for the same resource. An event
 * type not present as a key is treated as having no declared outgoing
 * restriction (anything may follow it) but can still appear as a value.
 */
export type TransitionGraph = Record<string, string[]>;

export interface CheckSequenceOptions {
  /** Declared allowed transitions. When omitted, the transition rule is skipped. */
  transitions?: TransitionGraph;
}
