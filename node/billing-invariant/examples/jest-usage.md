# CI test-assertion usage (Jest / Vitest)

Drop `checkInvariants` straight into a test that replays a webhook log or a
Stripe test-clock-driven scenario:

```typescript
// billing-invariants.test.ts
import { checkInvariants } from "billing-invariant";
import events from "./fixtures/subscription-upgrade-webhook-log.json";

test("subscription upgrade scenario produces consistent billing math", () => {
  const violations = checkInvariants(events);

  if (violations.length > 0) {
    console.error(JSON.stringify(violations, null, 2));
  }

  expect(violations).toHaveLength(0);
});
```

Because `events` is just plain JSON (whatever your webhook handler already
logs, or whatever your test-clock scenario produces), no live Stripe API
calls or network access are needed to run this test in CI.

This exact pattern works unchanged under Jest (CJS or ESM config) and
Vitest — `billing-invariant` ships both module formats.
