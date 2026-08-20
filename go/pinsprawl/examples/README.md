# Example

`infra/` is a two-module Terraform repo with two seeded issues:

- `modules/network` pins `hashicorp/aws ~> 5.0`; `modules/compute` pins
  `~> 4.0` — a PS001 blocker.
- `modules/compute`'s `random` provider has no version constraint — a
  PS002 warning.

Run:

```sh
pinsprawl check examples/infra
```

Expected: exit code `1`, one PS001 blocker and one PS002 warning printed.
