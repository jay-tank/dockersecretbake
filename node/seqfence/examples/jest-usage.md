# CI usage pattern

```typescript
import { checkSequence } from "seqfence";
import { loadWebhookLog } from "./test-helpers";

const shipmentTransitions = {
  "shipment.created": ["shipment.out_for_delivery"],
  "shipment.out_for_delivery": ["shipment.delivered", "shipment.failed"],
};

test("captured carrier webhook log is safe to process in arrival order", async () => {
  const events = await loadWebhookLog("carrier-scenario.json");
  expect(checkSequence(events, { transitions: shipmentTransitions })).toHaveLength(0);
});
```

This also works dropped straight into a webhook handler's ingestion path
(not just tests) as a runtime guard before applying an event's fields to
your local state.
