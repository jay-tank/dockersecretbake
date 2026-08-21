# Design details

## The gap this fills

A common CI/CD pattern splits Terraform into two pipeline stages:

1. **Plan stage** (e.g. on PR open): `terraform plan -out=tfplan.binary`.
   The plan artifact is saved (uploaded, cached, whatever).
2. **Apply stage** (e.g. after manual approval, sometimes hours or days
   later): `terraform apply tfplan.binary`.

If the `.tf` source changes between stage 1 and stage 2 -- a new commit
lands on the branch, someone rebases, a force-push happens, an unrelated
PR merges into the same branch -- the saved plan file no longer reflects
current source. Terraform may still apply it, either failing with an
unhelpful error partway through, or (worse) succeeding and applying
infrastructure changes that were never reviewed in their final form.

### What already exists, and why it doesn't cover this

- **Terraform's own "Saved plan is stale" error** fires when the
  *remote state* changed after the plan was created (a serial/lineage
  mismatch on the state backend). It says nothing about whether the `.tf`
  *source* changed. A plan can be perfectly "fresh" by Terraform's own
  definition while being computed against `.tf` files that were edited
  five minutes after the plan ran.
- **Atlantis** re-plans a PR when new commits land, and can be configured
  to require the branch be up to date (undiverged) before apply -- but
  this is a property of Atlantis's own hosted webhook-driven orchestration
  loop, not something you get from a plain `terraform plan`/`apply`
  invocation. If you're not running Atlantis, you don't get it.
- **Spacelift / env0** solve the same class of problem the same way: by
  owning the whole plan -> approve -> apply workflow as a hosted service,
  gating apply on the tracked commit/source state their platform already
  knows about.

**Honest bottom line:** if your team already runs Atlantis, Spacelift, or
env0, this specific staleness problem is very likely already solved for
you by that orchestrator's built-in re-plan/undiverged-apply behavior.
tfplanstale's value is for teams that are NOT running one of those
platforms -- e.g. plain GitHub Actions or GitLab CI pipelines invoking raw
`terraform plan` / `terraform apply` commands, which remains an extremely
common setup. tfplanstale gives those pipelines an equivalent, standalone,
zero-infrastructure staleness check with a single CLI binary and no
webhook service, no hosted control plane, and no requirement to adopt a
different Terraform workflow tool.

## What is hashed, and why

### The plan's configuration hash (`record`, informational)

`tfplanstale record` parses `configuration.root_module` (recursing into
`module_calls`) from the `terraform show -json <planfile>` output, and
computes a deterministic sha256 hash over each resource's address, mode,
type, name, and `expressions` block.

The key insight: the `configuration` section of the plan JSON is a
faithful snapshot of what the `.tf` files said *at plan time*, before
provider defaults, computed attributes, or remote state values are merged
into the final plan. It is the part of the plan JSON closest to "the
source, as Terraform understood it, when the plan was made." This hash is
recorded in the manifest for reference/auditing, but it is NOT what
`check` compares against current source -- see below for why.

### The `.tf` source hash (the actual staleness signal)

Fully reimplementing HCL parsing and Terraform's own configuration-merging
logic (variable defaults, `for_each`/`count` expansion, module resolution,
provider schema-aware normalization) to make the plan's `configuration`
hash directly comparable to a fresh parse of the `.tf` directory is a large
undertaking, well out of scope for a v0.1 CLI. Attempting it and getting
it subtly wrong would be worse than not attempting it: a tool that
sometimes says "fresh" when it isn't is actively dangerous.

Instead, v0.1 takes the pragmatic, honestly-scoped approach:

- `tfplanstale record <planfile.json> <tf-dir> --out <manifest>` computes
  a hash of the current `.tf` source in `<tf-dir>` **at the moment the
  plan was generated**, and writes it (alongside the plan's configuration
  hash, for reference) into a small sidecar manifest JSON file.
- `tfplanstale check <manifest> <tf-dir>` recomputes the `.tf` source hash
  **at apply time** and compares it against the hash captured in the
  manifest.

This is honest about a real limitation: **tfplanstale cannot determine a
plan's "true" staleness from the plan JSON alone.** It needs to have
captured the source hash at plan-generation time to have something to
compare against later. This means adopting tfplanstale requires a
one-time pipeline change: call `tfplanstale record` in your plan stage
(alongside `terraform show -json`) and `tfplanstale check` in your apply
stage (immediately before `terraform apply`). It is not a zero-integration
tool you can point at an existing plan file after the fact with no prior
setup -- and this document says so plainly rather than implying otherwise.

### How the `.tf` source hash is computed

For a given directory:

1. List all files directly in the directory (non-recursive, matching how
   a single Terraform root module's `.tf` files live in one directory)
   whose name ends in `.tf`.
2. Sort the filenames lexically, for determinism independent of directory
   listing order.
3. For each file, in that sorted order: read its bytes, normalize line
   endings (CRLF/CR -> LF) and strip trailing whitespace from each line,
   then feed `---FILE:<name>---\n` followed by the normalized content and
   a newline into a running sha256 hash.
4. The final digest, hex-encoded and prefixed `sha256:`, is the source
   hash.

### Deliberate trade-off: full-content hashing is conservative, not smart

This is whitespace-normalized **full file content** hashing, not a
semantic HCL diff. That means:

- Editing a comment, reordering resource blocks, or reformatting a file
  will change the hash and be flagged as `TP001` stale, even though the
  actual infrastructure-affecting configuration is unchanged.
- Renaming a `.tf` file (even with byte-identical content) changes the
  hash, because the filename is included in the hash input.

This is a **deliberate design choice**, not an oversight. A false
positive (an unnecessary "stale, please re-plan") costs a team one extra
`terraform plan` run. A false negative (a genuinely stale plan silently
treated as fresh) can mean infrastructure changes get applied that don't
match what was actually reviewed -- a far more expensive and harder to
detect failure. tfplanstale always errs toward the conservative,
over-flagging side of that trade-off.

Teams who find comment-only changes triggering unwanted re-plans
frequently in practice should treat that as a signal to tighten their
plan/apply pipeline's window (record closer to apply, or apply closer to
record), not as a bug in tfplanstale.

## Manifest file format

```json
{
  "version": 1,
  "plan_file": "tfplan.json",
  "tf_dir": "./infra",
  "plan_config_hash": "sha256:...",
  "tf_source_hash_at_record": "sha256:...",
  "recorded_at": "2026-08-21T12:00:00Z"
}
```

`tf_source_hash_at_record` is the field `check` compares against.
`plan_config_hash` is carried through for auditing/debugging (e.g. to spot
that a plan was regenerated with genuinely different resource
configuration) but is not itself part of the staleness decision, per the
reasoning above.

## Findings

| Rule | Severity | Meaning |
|------|----------|---------|
| TP001 | blocker | Current `.tf` source hash does not match the hash recorded at plan-generation time. The plan is stale; do not apply it; regenerate the plan. |

## Exit codes

- `0`: fresh (hashes match)
- `1`: `TP001` stale
- `2`: usage error (manifest file not found or unparseable, `.tf` directory
  not found, or directory contains no `.tf` files)
