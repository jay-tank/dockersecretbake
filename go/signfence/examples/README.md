# Examples

- `unsigned-ci/` — a GitHub Actions workflow that builds, pushes, and
  `kubectl apply`s an image with no `cosign verify` step anywhere, plus a
  Kubernetes Deployment manifest with no accompanying image-verification
  policy in the tree. Running `signfence check` against it produces two
  SV001 blockers and one SV002 warning.
- `clean-ci/` — the same workflow shape, but with a `cosign verify` step
  added before deploy. Running `signfence check` against it produces no
  findings.

```bash
signfence check examples/unsigned-ci
signfence check examples/clean-ci
```
