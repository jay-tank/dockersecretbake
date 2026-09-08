# Details

## The gap

Container image signing has moved from niche to mainstream expectation:
Sigstore/cosign graduated to CNCF and is the de-facto standard for signing
OCI images and attestations, SLSA provenance is an increasingly common
build-pipeline requirement, and post-2023 US executive-order-driven supply
chain guidance pushed "sign your artifacts" into most serious CI/CD
maturity checklists. Kyverno and Connaisseur are real, widely deployed
Kubernetes admission controllers that can *enforce* signature verification
at deploy time — they will block an unsigned image from ever running in the
cluster.

But admission-time enforcement is a runtime safety net, not a pre-merge
static check. It requires a live cluster, the policy CRDs to already be
correctly installed and not accidentally bypassed (a common
misconfiguration), and it only ever fires at the moment someone tries to
deploy — after the image has already been built, pushed to a registry, and
potentially pulled and run in earlier pipeline stages (`docker run` for
integration tests, for example). Nothing statically scans a repository's
*CI workflow definitions themselves* — before any of that happens, at
pull-request time — and says "this workflow builds and pushes/deploys this
image, and at no point in this pipeline does anything call `cosign verify`
or `cosign verify-attestation`." That is the specific, narrow gap
`sigverifygap` targets.

## Prior-art check (verified via WebSearch, not assumed)

Two targeted searches were run:

1. `static analyzer container image signature verification missing CI gate`
2. `"cosign verify" lint CI gate github action check unsigned image static analysis`

**Findings:**

- Sigstore's own documentation, blog posts, and third-party tutorials
  (Civo, oneuptime.com, Encryption Consulting, cloudsecburrito.com, and
  others) all describe **how to sign and verify images with cosign inside a
  CI/CD pipeline** — i.e. how a team should wire `cosign sign` and
  `cosign verify` into their own workflow by hand. None of these describe a
  standalone tool that *statically audits an existing repository* for the
  absence of that step.
- The `cosign-installer` GitHub Action and Sigstore's own CI quickstart
  guide provide the building blocks for a team to add verification
  themselves — again, not a linter/auditor that flags when a team forgot
  to.
- Kyverno's and Connaisseur's own documentation is entirely about
  **admission-time enforcement** — a live policy resource in a running
  cluster that blocks non-conformant Pods — not a static, offline,
  pre-merge repository scan.
- No dedicated lightweight CLI was found that: (a) parses GitHub Actions
  workflows *and* GitLab CI *and* raw Kubernetes manifests in one pass, (b)
  requires no cluster connection or credentials, and (c) flags the specific
  shape "this pipeline pushes/runs/deploys an image and never calls
  `cosign verify` anywhere in the same file."

This is reported honestly: absence of a documented tool in these two
targeted searches is evidence, not proof, that nothing has ever covered
this exact case — supply-chain tooling is a fast-moving space and a closely
overlapping tool could exist under a name these searches didn't surface.
If one is later found, it should be added here rather than treated as a
reason this tool has no value: the zero-config, no-cluster-needed,
three-ecosystems-in-one-pass shape is still a meaningfully different
posture from either "how to add cosign to your pipeline" tutorials or
cluster-side admission enforcers.

## Design choices, stated honestly

- **Whole-file gate, not step-ordered.** The spec for this tool treats a
  workflow/pipeline file as fully covered if `cosign verify` appears
  *anywhere* in it, regardless of whether it runs before or after the
  triggering step. A pipeline that verifies a signature *after* pushing
  (which is a legitimate order for verifying what you just built) is not
  flagged. This trades some precision for simplicity and fewer false
  positives from step-ordering edge cases across two very different YAML
  schemas (GitHub Actions job/step graphs vs. GitLab CI's flatter job map);
  a future version could add ordering awareness as an opt-in stricter mode.
- **Raw-line matching, not full semantic YAML parsing, for trigger/cosign
  detection.** This is deliberate: GitHub Actions `run:` blocks are
  arbitrary shell script text, and matching keywords in that text is
  inherently a textual, not structural, problem. It also means an inline
  `# sigverifygap:ignore` comment on a `run: |` block line survives into
  the scanned text (YAML block scalars preserve their content verbatim),
  which is what makes the inline-ignore mechanism work at all — a fully
  structural YAML parse would have the YAML library strip that comment
  before this tool ever saw it.
- **SV002 is intentionally lower confidence.** A repository's Kubernetes
  manifests frequently live in a different repo from its cluster-wide
  admission policies (a common split: app repos vs. a platform/cluster-config
  repo). `sigverifygap` can only see what's in the directory tree it's
  pointed at, so SV002 is a warning, not a blocker, and does not fail CI by
  default (`--strict` opts in to failing on it).
- **Trivial images are skipped.** An `image: scratch` reference is never
  flagged — it is never itself pulled from a registry, so a signature check
  on it is meaningless. This mirrors the spec's ask to avoid false positives
  on trivial placeholder image values.
- **Templated manifests are skipped, not partially parsed.** A Helm chart
  template full of unresolved `{{ .Values.* }}` directives isn't valid YAML
  and has no template engine to resolve it here; rather than guess or
  half-parse, `sigverifygap` skips any file containing `{{` entirely. Point
  it at rendered/raw manifests (`helm template` output, or plain
  Deployment YAML) for real coverage.
