# queuewatchdog

[![Gem Version](https://img.shields.io/gem/v/queuewatchdog.svg)](https://rubygems.org/gems/queuewatchdog)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Checks Rails 8's Solid Queue for jobs claimed by a dead worker (stale
heartbeat) or claimed far longer than expected (hung) — **before** they
sit silently blocking your queue.

Solid Queue has no built-in mechanism for this today — it's a documented,
maintainer-acknowledged gap, and there's an open GitHub issue on
`rails/solid_queue` requesting it. Existing ecosystem tools
(`solid_queue_monitor`, `mission_control-jobs`) are passive dashboards for a
human to look at, not an active watchdog that detects and flags stuck jobs.

## Quick start

```bash
gem install queuewatchdog
queuewatchdog check --processes processes.json --claimed claimed.json
```

```
queuewatchdog: 2 finding(s)
[QW001] job 42 is claimed by process 7, whose last heartbeat was 900s ago (stale_after=300s)
[QW002] job 43 has been claimed for 3600s (max_duration=1800s), though process 3 is alive
```

Exits `1` if any finding, `0` otherwise — wire it into a scheduled CI/cron
check or an alerting pipeline.

## As a library

```ruby
require "queuewatchdog"

findings = QueueWatchdog.check(
  processes: processes,               # [{ id:, name:, last_heartbeat_at: Time }, ...]
  claimed_executions: claimed_executions, # [{ job_id:, process_id:, created_at: Time }, ...]
  now: Time.now,                      # injectable
  stale_after: 300,
  max_duration: 1800,
)

findings.each { |f| puts "[#{f.code}] #{f.message}" }
```

`processes` and `claimed_executions` mirror Solid Queue's own
`solid_queue_processes` and `solid_queue_claimed_executions` table shapes —
export them however suits your app (a Rake task, a Rails console one-liner,
a scheduled job) and hand the resulting arrays/JSON to queuewatchdog.

## v0.1 scope

- Two checks: **QW001** (claim's process has a stale heartbeat — presumed
  dead) and **QW002** (claim held longer than `max_duration`, even with a
  live process).
- Operates on **already-fetched data** — no live database connection. You
  supply the two arrays (or two JSON files for the CLI); queuewatchdog
  never queries Postgres/Solid Queue directly. This keeps it fully testable
  with fixtures and usable in any environment, including CI.
- Not in scope yet: a Rails-native adapter that queries Solid Queue's
  tables directly via ActiveRecord, automatic requeueing/recovery of stuck
  jobs, and any non-Solid-Queue backend (Sidekiq, GoodJob, etc.).

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete API/CLI reference.

## Requirements

Developed and tested against Ruby 3.0.2. No known incompatibility with
newer 3.x versions, but not yet verified against them.

## License

MIT
