import type {
  StripeBalanceTransactionEvent,
  StripeChargeEvent,
  StripeEvent,
  Violation,
} from "../types.js";

function isBalanceTransactionEvent(event: StripeEvent): event is StripeBalanceTransactionEvent {
  return (
    event.type === "customer.balance_transaction.created" ||
    event.type === "customer.balance_transaction.updated"
  );
}

function isChargeEvent(event: StripeEvent): event is StripeChargeEvent {
  return event.type === "charge.succeeded" || event.type === "credit_note.created";
}

/**
 * Walks balance-transaction events chronologically per customer and flags
 * any decrease in credit balance (`ending_balance`) that isn't backed by a
 * matching charge/debit event (a `charge.succeeded` or `credit_note.created`
 * event for the same customer, anywhere in the event sequence, whose
 * amount accounts for the decrease).
 */
export function checkCreditConservation(events: StripeEvent[]): Violation[] {
  const violations: Violation[] = [];

  const sorted = [...events].sort((a, b) => a.created - b.created);

  // Pre-index charge/debit amounts per customer so a decrease can be
  // matched against any charge event for that customer in the sequence.
  const chargeAmountsByCustomer = new Map<string, number[]>();
  for (const event of sorted) {
    if (!isChargeEvent(event)) continue;
    const customer = event.data.object.customer;
    if (!customer) continue;
    const list = chargeAmountsByCustomer.get(customer) ?? [];
    list.push(Math.abs(event.data.object.amount));
    chargeAmountsByCustomer.set(customer, list);
  }

  const lastBalanceByCustomer = new Map<string, number>();

  for (const event of sorted) {
    if (!isBalanceTransactionEvent(event)) continue;

    const balanceTx = event.data.object;
    const customer = balanceTx.customer;
    const lastBalance = lastBalanceByCustomer.get(customer);

    if (lastBalance !== undefined && balanceTx.ending_balance < lastBalance) {
      const decrease = lastBalance - balanceTx.ending_balance;
      const chargeAmounts = chargeAmountsByCustomer.get(customer) ?? [];
      const isJustified = chargeAmounts.some((amount) => amount === decrease);

      if (!isJustified) {
        violations.push({
          rule: "credit-conservation",
          message: `Customer ${customer} credit balance decreased from ${lastBalance} to ${balanceTx.ending_balance} (decrease of ${decrease}) with no matching charge/debit event.`,
          eventIds: [event.id],
          expected: lastBalance,
          actual: balanceTx.ending_balance,
        });
      }
    }

    lastBalanceByCustomer.set(customer, balanceTx.ending_balance);
  }

  return violations;
}
