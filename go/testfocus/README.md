# testfocus

[![CI](https://github.com/jay-tank/testfocus/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/testfocus/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/jay-tank/testfocus.svg)](https://pkg.go.dev/github.com/jay-tank/testfocus)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Turns a Go coverage profile and git commit history into a single ranked
worklist of **what to test next** — combining low coverage with high churn,
instead of reporting either signal alone.

`go test -cover` tells you a coverage percentage. `git log` tells you which
files change a lot. Neither tells you where to spend your next hour of
test-writing time. `testfocus` does, by scoring every file on both signals
together and sorting the result.

## Quick start

```bash
go install github.com/jay-tank/testfocus@latest
go test -coverprofile=coverage.out ./...
testfocus rank --coverage=coverage.out --repo=. --top=10
```

```
SCORE  COVERAGE   CHURN     FILE
2000.0 0.0%       20        internal/billing/reconcile.go
500.0  50.0%      10        internal/billing/invoice.go
0.0    100.0%     5         internal/billing/util.go
```

## How the score works

```
score = churn * (100 - coveragePercent)
```

A file with 0% coverage and heavy recent churn scores highest — it's the
riskiest untested surface actively being changed. A fully-covered file
scores 0 no matter how often it changes; an untouched file scores 0 no
matter how little it's covered. See [DETAILS.md](DETAILS.md) for the full
rationale.

## v0.1 scope

- Parses the standard Go coverage profile text format
  (`go test -coverprofile=...`), aggregated per file.
- Churn is commit count per file via `git log --follow`, or any
  caller-supplied `map[string]int` when used as a library.
- One combined score, sorted descending. No per-function granularity yet.

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete CLI/exit-code reference.

## License

MIT
