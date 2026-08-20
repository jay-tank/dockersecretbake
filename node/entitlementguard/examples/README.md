# Examples

- [`example-usage.ts`](./example-usage.ts) — declares a partial App Store
  notification handler's coverage, runs `checkCoverage`, and prints the
  gaps found (including both an EG001 missing-type gap and an EG002
  missing-subtype-distinction gap). Also shows the same check against a
  fully-covered Google Play declaration, and the CI-assertion pattern
  from [docs/USAGE.md](../docs/USAGE.md).

Run it directly with `tsx` or after building:

```bash
npx tsx examples/example-usage.ts
```
