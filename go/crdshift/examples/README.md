# crdshift examples

- `sample-crd.yaml` — a CRD manifest whose v1→v2 bump exercises all three
  v0.1 checks at once (a removed field, a newly-required field with no
  default, and a field type change). Try it immediately:

  ```bash
  crdshift check examples/sample-crd.yaml
  ```

  Expect exit code 1 and three findings (CS001, CS002, CS003).
