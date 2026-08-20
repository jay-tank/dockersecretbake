## Migration Guide

This migration involves 6 changes: 2 field removeds, 3 field addeds, 1 default changed. 1 of these change is breaking and requires action: `apiKey`.

1. Field `timeout` was removed. Delete it from your config — it is no longer read by the new version.

2. Field `legacyMode` was removed. Delete it from your config — it is no longer read by the new version.

3. Field `timeoutMs` was added (type: number, optional). It defaults to 30000 if you don't set it. No action is required unless you want to override it.

4. Field `apiKey` was added and is now required, with no default value. You must add `apiKey` (type: string) to your config, or the new version will fail validation.

5. Field `region` was added (type: string, required, but defaulted). It defaults to "us-east-1" if you don't set it. No action is required unless you want to override it.

6. The default value of `retries` changed from 3 to 5. This only affects you if you were relying on the old default by omitting `retries` from your config — set it explicitly if you need the old behavior.
