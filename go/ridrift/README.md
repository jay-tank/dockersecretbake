# ridrift

[![CI](https://github.com/jay-tank/ridrift/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/ridrift/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/jay-tank/ridrift.svg)](https://pkg.go.dev/github.com/jay-tank/ridrift)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Flags Reserved Instance / Savings Plan commitments that are quietly wasting
money — either sitting underused, or mis-sized so that on-demand spend keeps
piling up right next to unused committed capacity.

Cost platforms (Kubecost, CloudHealth, Vantage, CloudZero) surface RI/Savings
Plan utilization and coverage as dashboard metrics inside a full SaaS
platform. Nothing offline, deterministic, and CI-gateable turns those two
numbers into a pass/fail check with an estimated dollar figure attached —
that's the gap `ridrift` fills.

## Quick start

```bash
go install github.com/jay-tank/ridrift@latest
ridrift check examples/commitments.csv
```

```
Found 3 commitment drift finding(s), an estimated $5580.00/month exposed:

  [RD001][BLOCKER] (sp-batch-c6i-usw2) SavingsPlan c6i/us-west-2 is only 38.0% utilized (floor 70%) — an estimated $3720.00/month of the $6000.00 commitment is unused.
  [RD002][WARN] (ri-cache-r6g-euw1) RI r6g/eu-west-1 has only 55.0% coverage (floor 80%) while $900.00/month is still spent on-demand for matching usage — the commitment is mis-sized or mis-targeted.
  [RD001][BLOCKER] (sp-legacy-m4-use1) SavingsPlan m4/us-east-1 is only 20.0% utilized (floor 70%) — an estimated $960.00/month of the $1200.00 commitment is unused.
```

Exit code `1` on any RD001 (blocker) finding — wire it into a monthly FinOps
CI job to catch commitment drift before it compounds another billing cycle.

## v0.1 scope

- Two deterministic checks: RD001 (utilization below floor — hard waste)
  and RD002 (coverage below floor with active on-demand spend — mis-sized
  commitment).
- Reads a commitment-utilization CSV export (the numbers your cloud
  provider's Cost Explorer / Cost Management RI & Savings Plan reports
  already give you) — no live cloud API calls, no credentials.
- Not yet covered: multi-period trend detection (a commitment that *used to*
  be well-utilized and has since drifted) — v0.1 is a single-snapshot check.

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete CLI/exit-code reference.

## License

MIT
