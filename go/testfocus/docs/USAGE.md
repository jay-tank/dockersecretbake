# testfocus — Usage Reference

## Installation

```bash
go install github.com/jay-tank/testfocus@latest
```

Or download a prebuilt binary from the GitHub Releases page once available.

## CLI

```bash
testfocus rank --coverage=<coverage.out> [--repo=.] [--top=N] [--json]
```

- `--coverage=<file>` (required) — path to a Go coverage profile produced
  by `go test -coverprofile=coverage.out ./...`.
- `--repo=<dir>` (default `.`) — path to the git repository to compute
  commit-churn counts from, via `git log --follow` per file found in the
  coverage profile.
- `--top=N` (default: no limit) — only show the top N entries by score.
- `--json` — emit the worklist as a JSON array instead of a text table.

## Example

```bash
go test -coverprofile=coverage.out ./...
testfocus rank --coverage=coverage.out --repo=. --top=5
```

```
SCORE  COVERAGE   CHURN     FILE
2000.0 0.0%       20        internal/billing/reconcile.go
500.0  50.0%      10        internal/billing/invoice.go
0.0    100.0%     5         internal/billing/util.go
```

JSON output:

```bash
testfocus rank --coverage=coverage.out --repo=. --top=1 --json
```

```json
[
  {
    "file": "internal/billing/reconcile.go",
    "coveragePercent": 0,
    "churn": 20,
    "score": 2000
  }
]
```

## Scoring

```
score = churn * (100 - coveragePercent)
```

Higher score = higher priority to write tests for. See
[DETAILS.md](../DETAILS.md) for the rationale.

## Exit codes

- `0` — the tool ran successfully and produced a worklist, **regardless of
  what that worklist contains**. testfocus is an informational ranking
  tool, not a pass/fail CI gate — even a worklist topped by a file at 0%
  coverage with heavy churn exits `0`. This differs deliberately from
  static-analysis gates elsewhere in this portfolio (e.g. crdshift), which
  exit non-zero on findings to block CI. If you want to gate a build on
  testfocus's output, parse the `--json` output yourself and apply your
  own threshold.
- `2` — usage error: missing/unknown flag, bad `--top` value, unreadable
  coverage file, or a malformed coverage profile.

## What v0.1 does NOT do (by design)

- No per-function granularity — coverage and churn are aggregated per
  file, not per function.
- No time-decay on churn (a commit from 3 years ago counts the same as one
  from yesterday).
- No renamed-file history merging beyond what `git log --follow` itself
  detects.
