# ridrift — Usage Reference

## Installation

```bash
go install github.com/jay-tank/ridrift@latest
```

Or download a prebuilt binary from the GitHub Releases page once available.

## CLI

```bash
ridrift check <commitments.csv> [--json] [--min-utilization N] [--min-coverage N]
```

- `<commitments.csv>` — a commitment-utilization CSV export. See
  [input schema](#input-schema) below.
- `--json` — emit findings as a JSON array instead of human-readable text.
- `--min-utilization N` — utilization floor percentage for RD001 (default
  `70`).
- `--min-coverage N` — coverage floor percentage for RD002 (default `80`).

## Input schema

A CSV with a header row. Column order doesn't matter; these columns must be
present:

| Column | Meaning |
|---|---|
| `id` | Commitment identifier (free text). |
| `type` | `RI` or `SavingsPlan` (free text, shown as-is in findings). |
| `family` | Instance family / SKU family the commitment applies to. |
| `region` | Cloud region the commitment applies to. |
| `monthly_commitment_usd` | What you pay per month for this commitment, used or not. |
| `utilization_pct` | 0–100: how much of the commitment was actually used over the measured period. |
| `coverage_pct` | 0–100: how much of matching usage the commitment covered over the measured period. |
| `on_demand_spend_usd` | On-demand USD spent per month on usage matching this commitment's family/region. |

Example row:

```csv
id,type,family,region,monthly_commitment_usd,utilization_pct,coverage_pct,on_demand_spend_usd
ri-web-m5-use1,RI,m5,us-east-1,4200,91.0,88.0,50.00
```

## Exit codes

- `0` — no RD001 blockers found (RD002 warnings may still be present).
- `1` — at least one RD001 blocker finding. Use this in CI to gate a
  monthly/weekly FinOps commitment-review job.
- `2` — usage error (bad arguments, file not found, missing/invalid CSV
  column, non-numeric field).

## Detection rules (v0.1)

| Code | Severity | Rule | Estimated waste figure |
|---|---|---|---|
| RD001 | blocker | `utilization_pct` below the utilization floor | `monthly_commitment_usd × (1 − utilization_pct/100)` — the unused share of the commitment. |
| RD002 | warn | `coverage_pct` below the coverage floor **and** `on_demand_spend_usd > 0` | `on_demand_spend_usd` — the on-demand spend the commitment should be absorbing but isn't. |

RD002 deliberately does not fire when `on_demand_spend_usd` is `0`: a
low-coverage commitment with no on-demand spend behind it isn't actively
costing anything extra right now.

## What v0.1 does NOT check (by design)

- Trend over time — v0.1 evaluates a single reporting-period snapshot per
  commitment, not utilization/coverage drift across periods (planned for
  v0.2).
- What to buy/exchange instead — ridrift flags drift, it doesn't recommend
  a replacement purchase.
- Anything requiring a live cloud API call or credentials — input is always
  a CSV export you already have.
