# ridrift — Design Details

## Why this exists

Reserved Instances and Savings Plans are FinOps' oldest cost lever, and
every mature platform (Kubecost, CloudHealth, Vantage, CloudZero, AWS Cost
Explorer itself) reports two numbers for each commitment: **utilization**
(how much of what you committed to was actually used) and **coverage** (how
much of your matching usage the commitment actually covered). Those numbers
sit in a dashboard. Nothing turns them into a deterministic, offline,
CI-gateable pass/fail check with an estimated dollar figure attached —
verified via research at design time against the named incumbents plus
OptScale (the closest open-source match, itself a full self-hosted
platform, not a small CLI). `ridrift` is that check.

It deliberately does not try to be a cost-estimation or showback tool
(that's `costweave`/`chargepod`/`spikeseer`/`costtag` in this portfolio) —
it only reasons about the gap between a commitment's promise (money
committed) and its measured outcome (money actually used / actually
covering usage).

## Two failure modes, kept separate on purpose

A commitment can go wrong two different ways, and conflating them produces
a confusing single "drift score":

1. **Underused (RD001)** — you're paying for capacity you never draw on.
   The unused share is money burned with certainty, regardless of anything
   else. Blocker: always worth flagging.
2. **Mis-sized/mis-targeted (RD002)** — the commitment *is* being used
   (utilization can be perfectly healthy) but it doesn't match where actual
   usage is landing (wrong instance family, wrong region, wrong AZ scope),
   so on-demand spend keeps accumulating right next to it. Warn: this is a
   sizing/targeting problem, not simple waste, and the right fix is
   different (buy differently, not less).

`TestApplyRules_CoverageGapOnly` and
`TestApplyRules_NoCoverageGapWithoutOnDemandSpend` in `rules_test.go` pin
down exactly this separation: RD002 requires both low coverage *and*
nonzero on-demand spend, so a commitment nobody is straining against never
gets flagged.

## Architecture — four files, pipeline order

1. **`parse.go`** — reads a commitment-utilization CSV export (header-driven
   column lookup, order-independent) into `Commitment` structs. Pure
   parsing; rejects a missing required column or a non-numeric field with a
   row-numbered error.
2. **`rules.go`** — `Thresholds` (default 70% utilization floor / 80%
   coverage floor, both overridable) and `ApplyRules`, ridrift's two v0.1
   rules (RD001/RD002), each computing an `EstimatedWaste` dollar figure
   directly from the row's own numbers — no external price table, no
   guessing.
3. **`report.go`** — renders findings as text (with a summed total) or JSON.
4. **`main.go`** — CLI entry point (`ridrift check <commitments.csv>
   [--json] [--min-utilization N] [--min-coverage N]`), exits 1 on any
   RD001 blocker.

## Input schema

A CSV with a header row containing (in any order): `id`, `type`, `family`,
`region`, `monthly_commitment_usd`, `utilization_pct`, `coverage_pct`,
`on_demand_spend_usd`. This mirrors the fields already present in AWS Cost
Explorer's RI utilization/coverage reports and Azure Cost Management's
reservation utilization export, flattened into one row per commitment per
reporting period — deliberately not tied to one cloud's export format, so a
small script can produce it from any provider's report.

## Testing

Pure-function unit tests for `parse.go`/`rules.go`/`report.go` using Go's
standard `testing` package and `testdata/` fixtures — no network, no cloud
API. `main.go`'s `run()` function is tested directly (not via subprocess)
against fixtures, asserting stdout content and exit codes for the clean
case, the wasteful case, `--json`, custom thresholds, and CLI usage errors.

## Explicitly out of scope for v0.1

- Multi-period trend detection — flagging a commitment whose utilization
  has *dropped* over time, as opposed to a single snapshot below floor.
  Deferred to v0.2; requires a time-series input shape, not a single CSV
  row per commitment.
- Purchase-recommendation logic (what to buy instead) — ridrift only
  detects and quantifies drift in what's already been purchased.
- Any live cloud API call, credential, or provider-specific SDK — input is
  always a CSV export the user already has in hand.
