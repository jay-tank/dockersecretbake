# netpolgap

Find Kubernetes NetworkPolicy coverage gaps before they ship.

Kubernetes applies no NetworkPolicy by default: unless one exists, every pod
accepts unrestricted ingress. Nothing in `kubectl apply` or a Helm chart's
`--dry-run` catches a namespace where that never got fixed, or a Service that
started routing to pods a NetworkPolicy never learned about. Today that's a
manual, easy-to-forget security-review chore. netpolgap makes it a
deterministic, CI-friendly check.

## What it checks (v0.1)

- **NG001** (blocker) — a namespace has workloads (Pod/Deployment/StatefulSet/
  DaemonSet/ReplicaSet) but zero NetworkPolicy objects at all.
- **NG002** (blocker) — a Service selects pods that exist in the manifest set,
  but no NetworkPolicy in that namespace has a `podSelector` matching those
  pods' labels. The Service exposes them; nothing governs their ingress.
- **NG003** (warning) — a NetworkPolicy's `podSelector` matches zero existing
  workloads — almost always a stale policy or a label typo. An empty
  `podSelector: {}` (deliberately "select everything") is never flagged.

All three run against a static set of YAML manifests — no live cluster or
kubeconfig required.

## Install

```sh
go install github.com/jay-tank/netpolgap@latest
```

## Usage

```sh
netpolgap check manifests.yaml
netpolgap check manifests.yaml --json
```

Exit codes: `0` clean (or warnings only), `1` at least one blocker finding,
`2` usage/IO/parse error. See [docs/USAGE.md](docs/USAGE.md) for CI wiring.

## Scope

netpolgap reads a `---`-separated bundle of plain Kubernetes YAML (e.g. the
output of `kubectl kustomize`, `helm template`, or a concatenated manifests
directory). It does not talk to a cluster, does not evaluate NetworkPolicy
`ingress`/`egress` rule contents (port/CIDR/namespaceSelector-level
correctness), and does not model CNI-specific behavior. It answers one
narrow, high-value question: *is this pod's ingress governed by any policy
at all?*

## License

MIT — see [LICENSE](LICENSE).
