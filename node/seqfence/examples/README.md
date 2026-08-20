# Examples

- `sample-events.json` — a captured carrier webhook log reproducing a
  real, well-documented failure mode: a "delivered" event arriving before
  the "out for delivery" event for the same shipment.
- `jest-usage.md` — how to drop `checkSequence` into a CI test assertion
  (works the same with Vitest, Jest, or any other test runner).

Run the sample directly:

```bash
node -e "
const { checkSequence } = require('seqfence');
const events = require('./sample-events.json');
const transitions = {
  'shipment.created': ['shipment.out_for_delivery'],
  'shipment.out_for_delivery': ['shipment.delivered', 'shipment.failed'],
};
console.log(checkSequence(events, { transitions }));
"
```
