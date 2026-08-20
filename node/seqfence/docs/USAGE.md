# Usage

## Install

```bash
npm install --save-dev seqfence
```

## API

### `checkSequence(events: SequencedEvent[], options?: CheckSequenceOptions): Violation[]`

Runs the monotonic-sequence rule always, and the valid-transition rule
when `options.transitions` is given. Returns `[]` if the sequence is safe
to process in arrival order.

```typescript
import { checkSequence } from "seqfence";

const violations = checkSequence(events, {
  transitions: {
    "shipment.created": ["shipment.out_for_delivery"],
    "shipment.out_for_delivery": ["shipment.delivered", "shipment.failed"],
  },
});
```

### `SequencedEvent`

```typescript
interface SequencedEvent {
  resourceId: string;   // groups and orders events per resource
  type: string;         // event type, e.g. "shipment.delivered"
  id: string;            // opaque id, used only in violation reporting
  sequence?: number;     // provider-issued monotonic sequence number, if any
  receivedAt?: number;   // arrival order override; defaults to array index
}
```

### `Violation`

```typescript
interface Violation {
  rule: "monotonic-sequence" | "invalid-transition";
  message: string;
  resourceId: string;
  eventIds: string[]; // the specific event(s) that violate the check
}
```

### Individual rules

Each rule is also exported individually if you only want to run one:

```typescript
import { checkMonotonicSequence, checkValidTransition } from "seqfence";
```

- `checkMonotonicSequence(events)` — flags an event whose `sequence` is
  not strictly greater than the highest already seen for its
  `resourceId`, in arrival order.
- `checkValidTransition(events, transitions)` — flags an event whose
  `type` is not a declared legal next state from the previous event's
  `type`, for the same `resourceId`.

## Input shape

`events` is an array of `SequencedEvent` objects — map your own webhook
log into this shape (it does not mirror any specific provider's native
payload). Arrival order is `receivedAt` (ascending) when present on every
event, otherwise the order events appear in the array.

### Monotonic sequence input

Needs `sequence` populated on events you want checked. Events without
`sequence` are skipped by this rule.

### Valid transition input

Needs a `TransitionGraph`: a map from event type to the array of event
types legally allowed to follow it, for the same resource. An event type
absent from the graph is treated as unrestricted.

## CI usage pattern

```typescript
import { checkSequence } from "seqfence";
import { loadWebhookLog } from "./test-helpers";

test("captured carrier webhook log is safe to process in arrival order", async () => {
  const events = await loadWebhookLog("carrier-scenario.json");
  expect(checkSequence(events)).toHaveLength(0);
});
```

See [examples/](../examples/) for a runnable sample.
