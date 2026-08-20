# Example

```sh
go run . check examples/sample-manifests.yaml
```

Expected output:

```
Found 1 NetworkPolicy coverage gap(s):

  [NG002] (blocker) service/worker: service "worker" exposes pods in namespace "checkout" that no NetworkPolicy selects — they accept unrestricted ingress
```

`checkout/api` is covered by `allow-api`; `checkout/worker` has no
NetworkPolicy matching its `app: worker` label, so its Service exposes
uncovered pods.
