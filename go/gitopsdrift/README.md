# gitopsdrift

Resource-level drift detector between GitOps-declared desired state and the
actual live state of a cluster.

GitOps tools (ArgoCD, Flux) reconcile a *source of truth* — a Git repo of
manifests — against a live cluster. When reconciliation is healthy, ArgoCD's
own UI shows "Synced." But drift still happens quietly in the gaps:
`kubectl edit` hotfixes during an incident, a manual `kubectl scale`, a
break-glass patch that nobody reverted, an operator or admission webhook that
silently mutates a field ArgoCD doesn't consider significant. None of that
shows up until someone re-applies the "desired" manifest and something breaks
in a way nobody expected, or until the next audit asks "is the cluster
actually running what Git says it should be running?"

`gitopsdrift` answers that question directly and deterministically: point it
at a directory of rendered desired manifests (e.g. `kustomize build` or
`argocd app manifests` output) and a directory of live manifests (e.g.
`kubectl get -o yaml` dumps), and it reports exactly which resources drifted,
which fields changed, which declared resources are missing from the cluster,
and — optionally — which live resources aren't declared anywhere.

This is deliberately **not** another CRD-schema-evolution tool (see
`crdshift`, which is about how a CRD's schema itself changed between
versions) — `gitopsdrift` operates one level down, at the level of "does this
specific resource's actual field values match what Git says they should be."

## Install

```sh
go install github.com/jay-tank/gitopsdrift@latest
```

## Usage

```sh
gitopsdrift --desired ./rendered --live ./cluster-dump
```

```
[DRIFT001] blocker Deployment/payments/checkout: 2 field(s) differ from desired state
    spec.replicas: desired=3 live=5
    spec.template.spec.containers: desired=[...] live=[...]
[DRIFT002] warn Deployment/payments/ledger-sync: declared in desired state but not found in live cluster

2 finding(s)
```

Flags:

| Flag        | Meaning                                                              |
|-------------|-----------------------------------------------------------------------|
| `--desired` | directory of desired-state manifests (required)                      |
| `--live`    | directory of live-cluster manifests (required)                       |
| `--strict`  | also report live resources not declared anywhere in desired (DRIFT003) |
| `--json`    | emit findings as JSON instead of text                                |

Exit codes: `0` no actionable drift, `1` drift found, `2` usage/read error.

See [docs/USAGE.md](docs/USAGE.md) for how to produce the two input
directories from a real ArgoCD/Flux + cluster setup, and
[DETAILS.md](DETAILS.md) for the rule reference and design notes.
