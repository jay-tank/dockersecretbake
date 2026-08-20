# Examples

- `sample-events.json` — a Stripe webhook event log reproducing the shape
  of the real incident that motivated this package: a gift-subscription
  credit balance silently shrinking across several redemption events with
  no justifying charge.
- `jest-usage.md` — how to drop `checkInvariants` into a CI test assertion
  (works the same with Vitest, Jest, or any other test runner).

Run the sample directly:

```bash
node -e "
const { checkInvariants } = require('billing-invariant');
const events = require('./sample-events.json');
console.log(checkInvariants(events));
"
```
