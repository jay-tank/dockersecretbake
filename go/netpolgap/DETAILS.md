# Design details

## The gap

Kubernetes NetworkPolicy is opt-in and additive-only per pod: a pod with zero
matching NetworkPolicy accepts unrestricted ingress, full stop. Existing
tooling in this space skews toward two extremes that don't cover the
"is anything even applied" question:

- **Visualizers / graph tools** (e.g. kube-network-policy-visualizer) render
  what's there for a human to eyeball — they don't fail a CI job.
- **Runtime/behavioral generators** (Cilium Hubble, Calico audit mode) infer
  policies from observed traffic in a *running* cluster — they need a live
  workload and don't run against a manifest bundle in CI.

Nothing lightweight sits in between: a static, deterministic, exit-code-driven
check that a security reviewer or platform team can run in CI against
rendered manifests (from Helm/Kustomize) before they ever reach a cluster.
That's netpolgap's v0.1 scope.

## Why three checks, not more

Each check targets a distinct, unambiguous failure mode with no false-positive
risk from rule interaction:

- **NG001** is the coarsest and cheapest signal: an entire namespace with no
  NetworkPolicy at all. This is almost always either "we forgot" or "this
  namespace was never in scope for network segmentation" — worth a blocker
  either way.
- **NG002** narrows to the namespace that *does* have some policies but still
  leaves a specific Service's backing pods uncovered — the case NG001 can't
  see because the namespace isn't policy-free, just incompletely covered.
- **NG003** is the inverse problem: a policy that exists but binds to nothing,
  which usually means a rename or typo silently disabled real protection.
  It's a warning, not a blocker, because a dead policy is a maintenance smell,
  not an active exposure — the workload it *meant* to protect might already
  be covered by another, correctly-labeled policy.

## Deliberate non-goals for v0.1

- **No ingress/egress rule semantics.** Whether a NetworkPolicy's `ingress[].from`
  actually permits the traffic a pod needs is a correctness question that
  depends on intent, not just structure — out of scope for a tool that
  detects *absence* of coverage, not *misconfiguration* of coverage that
  exists.
- **No live cluster access.** Keeping netpolgap manifest-in, findings-out
  keeps it usable in CI without cluster credentials, and keeps output
  reproducible across runs.
- **No CNI-specific behavior.** Some CNIs (e.g. Cilium) support policy types
  NetworkPolicy doesn't (L7, DNS-based). netpolgap only reasons about the
  portable `networking.k8s.io/v1` NetworkPolicy object.
- **matchExpressions unsupported.** Only `matchLabels` selectors are
  evaluated in v0.1; a `matchExpressions`-only selector is treated as
  non-matching rather than guessed at, which is a deliberately conservative
  (may under-clear, never silently accepts a false negative that hides real
  risk) choice — see docs/USAGE.md for the operational implication.

## Data model

`parse.go` decodes each YAML document in the input independently and keeps
only four kinds it recognizes: `Pod`/`Deployment`/`StatefulSet`/`DaemonSet`/
`ReplicaSet` (as `Workload`, using the pod template's labels for controllers),
`Service`, and `NetworkPolicy`. Everything else is silently ignored, so
netpolgap tolerates being pointed at a full `helm template` dump that
includes ConfigMaps, Secrets, RBAC, etc.

Namespace defaulting mirrors Kubernetes: an object with no `metadata.namespace`
is treated as living in `default`.
