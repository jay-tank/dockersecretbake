# Details

## The gap

Terraform's own documentation calls out state locking as critical for any
team (or any CI system) that runs `terraform apply`/`plan` against shared
state: without a lock, two concurrent runs can write the state file at the
same moment, corrupting it or silently discarding one run's changes. Every
backend type implements locking differently, and several teams get this
wrong in practice: `s3` used to hard-require a separate DynamoDB table that
is easy to forget to provision (or to remove after a "just get it working"
first pass), and the whole DynamoDB-vs-native-locking landscape recently
changed with Terraform 1.9–1.11. Nothing in the Terraform toolchain itself
warns you at plan/apply time that your chosen backend has no working lock
— it just quietly lets two runs race.

`terraformstatelockgap` statically scans `terraform { backend "<type>" { ... } }`
blocks and flags the specific, verified cases where locking is genuinely
absent or has been explicitly disabled.

## Backend-by-backend research (verified, as of September 2026)

### `s3` — version-dependent, historically required `dynamodb_table`

Historically (pre-1.9), the `s3` backend had **no locking of its own at
all**; locking was bolted on via a separate `dynamodb_table` attribute
naming a DynamoDB table used purely for lock records. Omitting
`dynamodb_table` meant `terraform apply` ran with zero locking.

This changed recently:

- Terraform **1.9**: an experimental `use_lockfile` argument was added to
  the `s3` backend, implementing **S3-native locking** using S3 conditional
  writes (creating a lock object directly in the state bucket) — no
  DynamoDB table required.
- Terraform **1.10**: `use_lockfile` continued to be documented as
  experimental.
- Terraform **1.11**: the "experimental" label was removed from
  `use_lockfile` (it is now a supported, GA feature), and — notably —
  `dynamodb_table` (along with `dynamodb_endpoint` and
  `endpoints.dynamodb`) was marked **deprecated**, to be removed in a
  future minor version. Both arguments can still be set simultaneously to
  support a migration window.

**Verdict (TL001, blocker):** an `s3` backend block is flagged only when it
has **neither** `dynamodb_table` **nor** `use_lockfile = true` — i.e. no
locking mechanism in effect at all, old or new. A backend using either
mechanism (or both, during a migration) is clean. This tool does not
penalize use of the still-valid (if deprecated) `dynamodb_table` approach —
only the case of no locking configured whatsoever.

Sources:
- https://developer.hashicorp.com/terraform/language/backend/s3
- https://rafaelmedeiros94.medium.com/goodbye-dynamodb-terraform-s3-backend-now-supports-native-locking-06f74037ad39
- https://www.bschaatsbergen.com/s3-native-state-locking

### `gcs` — automatic, built-in, never flagged

The `gcs` backend uses Google Cloud Storage's own object-locking
capability automatically: Terraform creates a `<prefix>/<workspace>.tflock`
object in the same bucket via conditional writes whenever an operation
needs a lock, and releases it automatically when the operation completes.
There is no separate attribute to enable, disable, or misconfigure this —
it is simply how the backend behaves whenever a `bucket`/`prefix` is
configured.

**Verdict:** `gcs` backends are **never flagged** for missing locking —
there is no configuration state that would represent "locking off".

Sources:
- https://developer.hashicorp.com/terraform/language/backend/gcs (backend reference)
- https://scalr.com/learning-center/using-the-gcs-backend-block-in-terraform
- https://cloudwebschool.com/docs/gcp/devops-and-cicd/terraform-state-management/

### `azurerm` — automatic, built-in, never flagged

The `azurerm` backend locks the state blob using Azure Blob Storage's
native leasing feature: Terraform acquires a renewable (~15s, auto-renewed
while running) lease on the state blob for the duration of any operation
that needs a lock, and a concurrent run attempting to take the same lease
fails with a "state is locked" error rather than racing. This, too, is
automatic and requires no separate configuration attribute.

**Verdict:** `azurerm` backends are **never flagged** for missing locking,
for the same reason as `gcs` — there is no attribute that turns it off.

Sources:
- https://developer.hashicorp.com/terraform/language/backend/azurerm
- https://scalr.com/learning-center/using-the-azurerm-backend-block-in-terraform
- https://medium.com/developingnodes/how-to-manage-terraform-state-in-azure-blob-storage-870a80917450

### `consul` — locking on by default, can be explicitly disabled

The `consul` backend locks via Consul's own session mechanism
(`$path/.lock`), and this is **enabled by default** with no configuration
needed. It can, however, be explicitly turned off with `lock = false` in
the backend block — which HashiCorp's own guidance describes as something
"there is usually no good reason" to do.

**Verdict (TL001, blocker):** a `consul` backend block is flagged only when
`lock = false` is explicitly present. A block with `lock = true` or no
`lock` attribute at all (the default, safe case) is clean.

Sources:
- https://developer.hashicorp.com/terraform/language/state/backends
- https://spacelift.io/blog/terraform-state-lock

### `local` — locking works, but is inherently single-machine (softer finding)

The `local` backend locks the state file using OS-level filesystem locking
APIs. This genuinely works — but only on the single machine where the lock
is taken. It cannot coordinate two different machines (two engineers'
laptops, or two CI runners) that each hold their own copy of the state
file; nothing prevents both from running `terraform apply` at the same
moment. This is a fundamentally different problem shape from "locking is
literally absent or disabled" — the mechanism itself works fine within its
one-machine scope. It's a poor fit for any team/CI setup where more than
one machine might touch the same state.

**Verdict (TL002, warn):** every `local` backend block is flagged as a
warning (not a blocker) recommending a remote backend for team/CI use. This
does not fail the build by default.

Sources:
- https://developer.hashicorp.com/terraform/language/backend/local

## Why only two tiers (TL001 / TL002)

The research above supports a natural two-tier split:

- **TL001 (blocker)** — locking is either entirely absent (`s3` with no
  locking attribute of either generation configured) or has been actively
  turned off (`consul` with `lock = false`). Both are "state can be
  corrupted by an ordinary two-person race, right now, with default usage
  patterns."
- **TL002 (warn)** — `local`'s single-machine limitation is real but softer:
  it's a suitability/architecture concern (this backend doesn't scale to a
  team) rather than "locking is broken in a backend you already believe is
  safe for a team."

No natural second tier exists for `s3`, `gcs`, `azurerm`, or `consul` in
v0.1 scope: each of those backends' locking is either fully present,
fully absent, or explicitly disabled — there was no ambiguous/ weaker
middle case discovered during research that would justify inventing an
artificial TL-warn variant for them. This is a deliberate, honest scope
decision rather than a forced second rule.

## Out of scope for v0.1

- Backend types other than `s3`, `gcs`, `azurerm`, `consul`, `local` (e.g.
  `remote`/HCP Terraform, `http`, `kubernetes`, `cos`, `pg`, `oss`) are
  parsed (their block is still recognized as a `terraform` block) but not
  flagged by any rule — their locking models have not been verified here.
- Full HCL parsing (variable interpolation, `for_each`/dynamic blocks
  inside a backend configuration, `.tf.json` files) is not supported; this
  is a pragmatic regex/line-based block extractor, matching the convention
  used by this workspace's other Terraform-adjacent tools (`pinsprawl`,
  `tfplanstale`).
- Multiple `terraform{}`/`backend{}` blocks per file are each independently
  detected and checked, but partial/malformed blocks that don't parse as a
  balanced brace pair are silently skipped rather than reported as parse
  errors — a deliberate conservative choice to avoid false positives from
  a config this tool doesn't fully understand.
