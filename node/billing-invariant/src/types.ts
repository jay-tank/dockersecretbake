/**
 * Minimal local type definitions for the subset of Stripe webhook event
 * fields each rule actually needs. These are intentionally not a full
 * mirror of the `stripe` npm package's types — this library has zero
 * runtime (and zero type) dependency on `stripe`.
 */

/** A single line item on an invoice (subset of Stripe's InvoiceLineItem). */
export interface StripeInvoiceLineItem {
  id: string;
  amount: number;
  description?: string | null;
  /** True when this line item is a proration adjustment. */
  proration?: boolean;
}

/** Subset of Stripe's Invoice object. */
export interface StripeInvoiceObject {
  id: string;
  total: number;
  currency?: string;
  customer?: string | null;
  lines: {
    data: StripeInvoiceLineItem[];
  };
}

/** `invoice.created` / `invoice.updated` / `invoice.finalized` events. */
export interface StripeInvoiceEvent {
  id: string;
  type: "invoice.created" | "invoice.updated" | "invoice.finalized" | "invoice.paid";
  created: number;
  data: {
    object: StripeInvoiceObject;
  };
}

/** Subset of Stripe's Subscription object relevant to proration. */
export interface StripeSubscriptionObject {
  id: string;
  customer?: string | null;
  /**
   * Optional, non-standard extension field this library reads if present:
   * the expected total proration delta for the plan change that produced
   * this event (old plan price - new plan price, prorated for the
   * remaining period). Most real integrations attach this via metadata or
   * a side-channel when they want prorationConservation checked; if
   * absent, the rule has nothing to check for this event.
   */
  metadata?: {
    expected_proration_delta?: string;
    [key: string]: string | undefined;
  };
  /** Proration line items associated with this subscription-update event. */
  proration_items?: StripeInvoiceLineItem[];
}

/** `customer.subscription.updated` events. */
export interface StripeSubscriptionEvent {
  id: string;
  type: "customer.subscription.updated";
  created: number;
  data: {
    object: StripeSubscriptionObject;
  };
}

/** Subset of Stripe's Customer Balance Transaction object. */
export interface StripeCustomerBalanceTransactionObject {
  id: string;
  customer: string;
  /** Amount applied to the customer's balance, in the smallest currency unit. Negative values increase credit (Stripe convention: negative balance = credit owed to customer). */
  amount: number;
  /** Resulting balance on the customer after this transaction. */
  ending_balance: number;
  type:
    | "adjustment"
    | "applied_to_invoice"
    | "credit_note"
    | "initial"
    | "invoice_too_large"
    | "invoice_too_small"
    | "migration"
    | "subscription_cycle"
    | "unbilled_charge"
    | string;
}

/** `customer.balance_transaction.created` (or similar) events used to track credit balance. */
export interface StripeBalanceTransactionEvent {
  id: string;
  type: "customer.balance_transaction.created" | "customer.balance_transaction.updated";
  created: number;
  data: {
    object: StripeCustomerBalanceTransactionObject;
  };
}

/** A charge/debit style event that can justify a credit-balance decrease. */
export interface StripeChargeObject {
  id: string;
  customer?: string | null;
  amount: number;
}

export interface StripeChargeEvent {
  id: string;
  type: "charge.succeeded" | "credit_note.created";
  created: number;
  data: {
    object: StripeChargeObject;
  };
}

/** The union of every event shape this library understands. Unknown event types are ignored by every rule. */
export type StripeEvent =
  | StripeInvoiceEvent
  | StripeSubscriptionEvent
  | StripeBalanceTransactionEvent
  | StripeChargeEvent
  | { id: string; type: string; created: number; data: { object: Record<string, unknown> } };

export interface Violation {
  rule: "credit-conservation" | "proration-conservation" | "invoice-total-mismatch";
  message: string;
  eventIds: string[];
  expected: number;
  actual: number;
}
