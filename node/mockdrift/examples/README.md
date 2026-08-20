# Examples

- `real-user-service.mjs` — a small "real" module.
- `mock-user-service-drifted.mjs` — a manual mock of it that has drifted:
  it lost the `includeArchived` parameter on `getUser`, dropped `deleteUser`
  entirely, and still exports a `legacyFetchUser` the real module deleted
  long ago.
- `run-check.mjs` — loads both and runs `checkDrift`, printing findings.

Run it:

```sh
node examples/run-check.mjs
```
