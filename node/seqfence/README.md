# seqfence

[![CI](https://github.com/jay-tank/seqfence/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/seqfence/actions/workflows/ci.yml)
[![npm version](https://img.shields.io/npm/v/seqfence.svg)](https://www.npmjs.com/package/seqfence)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Validates a sequence of captured webhook events for out-of-order
processing risk — **before** a handler that assumes in-order delivery
silently corrupts state.

Webhook providers do not guarantee delivery order: retries, parallel
delivery workers, and network latency routinely reorder events. A carrier
webhook marking a shipment "delivered" before "out for delivery" is a
well-documented, real recurring failure mode. seqfence doesn't fix
delivery order — nothing can — it tells you, from a captured event log,
whether your handler's in-order assumption was actually violated.

## Quick start

```bash
npm install --save-dev seqfence
```

```typescript
import { checkSequence } from "seqfence";

const violations = checkSequence(events); // events: your captured webhook log

console.log(violations);
```

```
[
  {
    rule: 'monotonic-sequence',
    message: 'Resource order_9: event evt_2 (sequence 2) arrived after event evt_3 (sequence 3) — out-of-order or duplicate delivery risk.',
    resourceId: 'order_9',
    eventIds: [ 'evt_3', 'evt_2' ]
  }
]
```

Drop it straight into a test assertion:

```typescript
expect(checkSequence(events)).toHaveLength(0);
```

## What it checks (v0.1)

- **Monotonic sequence** — when events carry a provider-issued sequence
  number, flags any event whose sequence number is not strictly greater
  than one already seen for the same resource, in arrival order. Catches
  stale-overwrite risk from out-of-order or duplicate delivery.
- **Valid transition** — given a caller-declared state-transition graph
  (e.g. `{ "shipment.out_for_delivery": ["shipment.delivered"] }`), flags
  any event whose type is not a legal next state from the previous event's
  type for the same resource. Catches ordering violations even when the
  provider gives no sequence number at all.

Both rules key violations by `resourceId`, so unrelated resources never
interfere with each other's ordering.

## Module format

Ships as dual ESM + CJS with full TypeScript types for both:

```typescript
import { checkSequence } from "seqfence"; // ESM
```

```js
const { checkSequence } = require("seqfence"); // CJS
```

## v0.1 scope

- Two deterministic checks (above), given a captured event log — no live
  network calls, no replay, no chaos injection.
- Not yet covered: cross-resource causal ordering, duplicate-event-id
  detection (that's an idempotency concern, out of scope here), any
  automatic reconciliation/reordering of events.

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete API reference.

## Examples

See [examples/](examples/) for a sample event log and a CI test-assertion
usage pattern.

## License

MIT
