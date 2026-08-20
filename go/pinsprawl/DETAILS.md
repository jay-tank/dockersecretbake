# Details

## The gap

Multi-module Terraform/OpenTofu repositories (the common shape at any org
past a handful of engineers — one repo, many `modules/*` or `envs/*`
directories, each with its own `terraform { required_providers { ... } }`
block) let every module pin provider versions independently. Nothing in the
Terraform/OpenTofu toolchain itself checks whether those pins agree with
each other across the repo.

In practice this drifts silently:

- Module A pins `hashicorp/aws ~> 5.0`, module B (added later, or by a
  different team) pins `~> 4.0`. Both `terraform init` successfully in
  isolation. The first time someone runs `terragrunt run-all` or a
  root module that composes both, or upgrades one module without checking
  the other, they hit either an unexpected downgrade/upgrade or a provider
  version Terraform can't reconcile.
- A module's `required_providers` entry has a `source` but no `version` at
  all — fully floating, so `terraform init` picks up whatever the latest
  compatible release is at that moment, which is a different moment for
  every engineer's laptop and every CI run.
- Modules declare different `required_version` (Terraform/OpenTofu core
  version) constraints, so the same repo behaves differently depending on
  which module you `cd` into.

This is a resource-diff-adjacent problem but a distinct layer from the tools
that already exist in this portfolio and in the broader ecosystem:

- **tfdiffy** (this portfolio) collapses noisy `terraform plan` *output* —
  it operates on a single plan's diff, not on version-pin declarations
  across modules.
- **crdshift** (this portfolio) diffs Kubernetes CRD *schemas* between two
  versions — a completely different artifact (CRD YAML, not Terraform HCL).
- **costtag** (this portfolio) checks IaC resources for missing cost-
  allocation tags — a governance concern orthogonal to provider version
  pinning.
- **statepeek** (this portfolio) scans `.tfstate` for leaked plaintext
  secrets — a security concern, not a version-drift concern, and reads
  state rather than source.
- **Dependabot / Renovate** open PRs to bump a *single* module's provider
  version when a new release exists upstream — they don't cross-reference
  what every *other* module in the same repo already pins, so they don't
  catch or prevent the divergence problem.
- **`terraform providers lock`** and the `.terraform.lock.hcl` file record
  the resolved provider version *for one module's working directory* — they
  don't compare declared constraints *across* modules in a monorepo.
- **checkov / tflint** run security and style rules against Terraform HCL;
  neither ships a rule for cross-module provider-constraint divergence in a
  repo (tflint's own rule set is oriented at style/deprecated syntax/plugin
  syntax-per-provider, not the fleet-wide pin comparison).

`pinsprawl` fills that specific, narrow gap: static, deterministic,
zero-network analysis of declared version constraints across every module
in a repo, run in CI to fail the build the moment two modules disagree.

## Design choices

- **Regex/brace-matching HCL parsing, not a full HCL library.** v0.1 only
  needs to find `terraform { required_providers { name = { source = "..",
  version = ".." } } }` blocks and a top-level `required_version` string.
  A hand-rolled brace-depth scanner keeps the binary dependency-free and
  keeps the logic auditable in a couple hundred lines, matching the
  zero-dependency posture of other Go tools in this portfolio.
- **String-equality comparison, not semver range intersection.** v0.1
  flags constraint strings that are literally different (e.g. `~> 5.0` vs
  `~> 4.0`), which is already the vast majority of real-world drift. Range
  intersection (recognizing `>= 3.0` and `>= 3.0, < 4.0` as compatible) is
  a natural v0.2 without changing the CLI contract.
  Two constraint strings that are textually different but happen to
  overlap (e.g. `~> 5.0` and `>= 5.1, < 6.0`) will still be flagged in
  v0.1 — a conservative false-positive tradeoff that keeps the check
  simple and auditable; teams that intentionally use different constraint
  syntax for the same effective range can standardize on one syntax, which
  the tool then also verifies stays enforced.
- **A "module" is a directory containing `.tf` files**, not a formal
  Terraform module boundary (which would require full HCL module-call
  resolution). This is simple and matches how these repos are almost
  always laid out in practice.

## Verified via

- Read of the `.tf` file layout convention across multiple public
  Terraform monorepo examples (Gruntwork's `terragrunt-infrastructure-*`
  reference repos, HashiCorp's own module-structure guidance) confirms the
  "one `required_providers` block per module directory" pattern this tool
  assumes.
- Confirmed no existing tool in this portfolio, and no widely-used
  standalone OSS tool (tflint, checkov, terraform-docs, Dependabot/Renovate,
  Spacelift/Atlantis drift detection) performs this specific cross-module
  provider-constraint comparison as of 2026.
