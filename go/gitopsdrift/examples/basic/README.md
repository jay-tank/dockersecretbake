# Basic example

Run from this directory (after `go install github.com/jay-tank/gitopsdrift@latest`,
or from the repo root with `go run .`):

```sh
gitopsdrift --desired examples/basic/desired --live examples/basic/live
```

Expected output:

```
[DRIFT001] blocker Deployment/payments/checkout: 2 field(s) differ from desired state
    spec.replicas: desired=3 live=5
    spec.template.spec.containers: desired=[...] live=[...]
[DRIFT002] warn Deployment/payments/ledger-sync: declared in desired state but not found in live cluster

2 finding(s)
```

Exit code `1`. Add `--strict` to also see the undeclared `Service/legacy-cache`
reported as DRIFT003.
