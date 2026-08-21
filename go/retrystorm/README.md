# retrystorm

A static analyzer that flags HTTP/gRPC client retry configurations that are
missing exponential backoff and/or jitter, or have no visible maximum-attempts
cap — the exact "thundering herd" / "retry storm" failure mode where clients
retrying a failing dependency synchronize their retries and amplify a
partial outage into a full cascading failure, instead of helping the
dependency recover.

This is the opposite (and complementary) problem to a *missing-retry*
linter: retrystorm assumes retries are present and checks whether they are
configured **safely**. See [DETAILS.md](DETAILS.md) for the full gap
analysis, the exact call shapes recognized, and honest false-positive/
false-negative limits of this text/regex-based approach.

## Install

```sh
go install github.com/jay-tank/retrystorm@latest
```

Or build from source:

```sh
git clone https://github.com/jay-tank/retrystorm
cd retrystorm
CGO_ENABLED=0 go build -o retrystorm .
```

## Usage

```sh
retrystorm scan <source-dir> [--json] [--strict]
```

```sh
$ retrystorm scan ./examples/leaky
Found 7 unsafe retry configuration finding(s):

  [RS001] (blocker) examples/leaky/main.go:20 [retry-go]: retry.Do call has no exponential backoff configured...
  [RS002] (blocker) examples/leaky/main.go:28 [retry-go]: retry.Do call has exponential backoff but no jitter combined with it...
  [RS003] (warning) examples/leaky/main.go:37 [retry-go]: retry.Attempts(0) means unlimited retries in retry-go...
  ...
```

Exit codes:

| Code | Meaning |
|------|---------|
| `0`  | No findings, or only RS003 warnings without `--strict` |
| `1`  | At least one RS001/RS002 blocker finding, or a warning while `--strict` is set |
| `2`  | Usage error (bad args, missing/invalid source dir) |

See [docs/USAGE.md](docs/USAGE.md) for the full CLI reference and
[DETAILS.md](DETAILS.md) for what retrystorm detects and how.

## What it checks (v0.1)

- **`github.com/avast/retry-go`** — `retry.Do(...)` / `retry.DoWithData(...)` options
- **`github.com/hashicorp/go-retryablehttp`** — `retryablehttp.NewClient()` and
  `retryablehttp.Client{}` field assignments (`RetryWaitMin`, `RetryWaitMax`, `RetryMax`)
- **Hand-rolled retry loops** — `for i := 0; i < N; i++ { ... time.Sleep(x) ... }`
  with a constant sleep duration every iteration
- **gRPC-Go retry policy** service config — `"retryPolicy"` JSON with
  `BackoffMultiplier` / `MaxAttempts`

## Findings

- **RS001** (blocker) — fixed wait duration every attempt, no exponential growth at all
- **RS002** (blocker) — exponential backoff present but no jitter combined with it
- **RS003** (warning) — no visible maximum-attempts cap (use `--strict` to fail on this too)

## License

MIT — see [LICENSE](LICENSE).
