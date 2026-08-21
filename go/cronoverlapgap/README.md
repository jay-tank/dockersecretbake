# cronoverlapgap

A static analyzer for Kubernetes `CronJob` manifests that flags jobs relying
on the documented `concurrencyPolicy: Allow` default — the most common,
least-obvious CronJob footgun: a job that runs a little long silently starts
executing multiple instances of itself at once.

```sh
cronoverlapgap check manifests.yaml
```

```
Found 1 CronJob concurrency-overlap risk(s):

  [CO001] (blocker) cronjob/nightly-backup: cronjob "nightly-backup" fires
  every 5m0s (schedule "*/5 * * * *") with no concurrencyPolicy (defaults to
  Allow) and no activeDeadlineSeconds — a single hung or slow run has no time
  limit and will almost certainly overlap its own next scheduled run
```

## Why

Kubernetes' own docs are explicit: `concurrencyPolicy` defaults to `Allow`,
so if a CronJob run takes longer than its schedule interval, multiple
instances run concurrently. For anything mutating shared state — a backup,
a database migration lock, a data pipeline stage — that's a real, well
documented incident waiting to happen, and it usually surfaces first as
"why did last night's backup run twice."

cronoverlapgap finds two things no general-purpose manifest linter computes
today:

- **CO001 (blocker)** — a CronJob's schedule fires more often than every 15
  minutes (a real minimum-consecutive-fire-time calculation over the full
  cron grammar, not a guess) *and* its job template sets no
  `activeDeadlineSeconds`, *and* it has no `concurrencyPolicy: Forbid` or
  `Replace`. This is the highest-confidence combination: a hung run has no
  time limit and a very short window before the next scheduled run fires
  into it.
- **CO002 (warning)** — any other CronJob with no explicit
  `concurrencyPolicy` (or an explicit `Allow`), worth a human glance even
  when the schedule is slow, since Allow is rarely the deliberate right
  choice.

See [DETAILS.md](DETAILS.md) for the full honest comparison against
kube-score, kube-linter, kubeaudit, Polaris, Kubescape, and Datree, and
exactly what this tool's differentiation is (and isn't).

## Install

```sh
go install github.com/jay-tank/cronoverlapgap@latest
```

Or build from source:

```sh
CGO_ENABLED=0 go build -o cronoverlapgap .
```

## Usage

```sh
cronoverlapgap check <manifest.yaml> [--json] [--strict]
```

See [docs/USAGE.md](docs/USAGE.md) for exit codes, CI wiring, and how to
interpret each finding.

## Scope (v0.1)

- Parses `kind: CronJob` objects with `apiVersion: batch/v1` or the legacy
  `batch/v1beta1`.
- Understands standard 5-field cron syntax (minute/hour/day-of-month/month/
  day-of-week — steps, ranges, comma-lists, and wraparound ranges) plus the
  trivial `@hourly`/`@daily`/`@midnight`/`@weekly`/`@monthly`/`@yearly`/
  `@annually` descriptors. `@every` is not standard cron and is not
  supported.
- Computes each schedule's true minimum gap between two consecutive fires by
  simulation, not a heuristic guess.

Full limitations are documented in [DETAILS.md](DETAILS.md).

## License

MIT — see [LICENSE](LICENSE).
