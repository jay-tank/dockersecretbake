# DETAILS

## Rules

| Rule     | Severity | Meaning                                                                 |
|----------|----------|---------------------------------------------------------------------------|
| DRIFT001 | blocker  | Resource declared in desired state exists live, but one or more fields differ |
| DRIFT002 | warn     | Resource declared in desired state is absent from the live cluster entirely  |
| DRIFT003 | info     | Resource exists live but is not declared anywhere in desired state (only reported with `--strict`) |

Exit code is `1` if any DRIFT001/DRIFT002 finding exists, or if any DRIFT003
finding exists and `--strict` was passed. Exit code `0` means no actionable
drift. Exit code `2` is a usage or I/O error (bad flags, unreadable directory).

## Matching

Resources are matched between the desired and live sets by identity:
`apiVersion/kind/namespace/name` (cluster-scoped resources use `-` for the
namespace segment). This mirrors how a real GitOps controller identifies
"the same resource" — it does not attempt fuzzy or label-based matching.

## What counts as drift

Comparison is a structural walk of the parsed YAML document (with `status`,
`apiVersion`, `kind`, and known noise fields removed — see below) starting
from the *desired* side:

- A map key present in **both** documents is recursed into.
- A map key present in desired but **missing** from live is drift (something
  was declared but the cluster doesn't have it — e.g. a removed env var).
- A map key present in **live but not in desired is not drift** — a real
  cluster always carries fields desired manifests never mention: defaulted
  values, admission-webhook mutations, injected sidecars' unrelated fields,
  `status`. Reporting every one of those would make the tool useless through
  noise, so gitopsdrift only ever asks "did the fields Git actually declares
  end up wrong on the cluster," never "does the cluster have anything Git
  doesn't know about" (that question is DRIFT003, and it is opt-in via
  `--strict` for exactly this reason).
- Lists are compared as whole values (not diffed element-by-element) — a
  changed container image, an added/removed port, etc. surfaces as one
  field-level change on the containing list path. v0.1 intentionally keeps
  list handling simple and correct rather than attempting a positional/keyed
  list diff (e.g. matching containers by `name`), which is real complexity
  planned for a later version once real-world usage shows it's needed.

## Noise fields stripped before comparison

These are never part of "desired intent" and are always removed from both
sides before comparing, so they can never cause a false-positive drift:

- `status` (the entire subtree)
- `metadata.resourceVersion`, `.uid`, `.generation`, `.creationTimestamp`,
  `.managedFields`, `.selfLink`, `.finalizers`
- Annotations with a known tooling-generated prefix: `kubectl.kubernetes.io/last-applied-configuration`, `argocd.argoproj.io/*`, `fluxcd.io/*`, `kustomize.toolkit.fluxcd.io/*`

## Non-Kubernetes-shaped documents

Any YAML document without a top-level `kind` field is silently skipped — this
lets you point `--desired` at a raw kustomize source directory (which may
contain `kustomization.yaml` control files, not just resources) without
pre-filtering.

## Why this is a genuine gap

- **ArgoCD's own diff** (`argocd app diff`) only works against a live ArgoCD
  instance with API access, is Argo-specific (doesn't work for Flux or a bare
  kustomize-rendered pipeline), and mixes its diff logic with sync/health
  status rather than exposing a standalone, scriptable, deterministic CI gate.
- **`crdshift`** (an existing package in this portfolio) operates one level
  up: it diffs a CRD's *schema* across versions (is this OpenAPI schema a
  breaking change). `gitopsdrift` operates on concrete *resource instances*:
  did this specific Deployment's live fields actually match what Git
  declares. They answer different questions and can be used together.
- Nothing in the existing utility catalog (ciwatt, envsage, sloburn, etc.)
  addresses cluster-vs-Git resource drift at all — this is genuinely new
  ground for the portfolio, distinct from job-queue, log, CI-timing, and
  env-var-focused tools already covered.
