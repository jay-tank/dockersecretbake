# queuewatchdog — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay (autonomous finalization), pending implementation plan

## Problem

Rails 8's default job backend, Solid Queue, has a documented, maintainer-
acknowledged blind spot: it has no built-in mechanism to detect a job that's
claimed by a worker process whose heartbeat has since gone stale (the
process died) or a job that's been claimed far longer than expected (it's
hung). There's an open GitHub issue on `rails/solid_queue` itself requesting
this. Existing ecosystem tools (`solid_queue_monitor`, `mission_control-jobs`)
are passive dashboards for a human to look at — not an active watchdog that
detects and flags stuck/orphaned jobs.

## Goal

Ship `queuewatchdog` v0.1, a Ruby gem (library + CLI) that checks Solid
Queue's process/claimed-execution state for stuck jobs and reports them —
usable as a scheduled CI/cron check or wired into an alerting pipeline.

## Scope (v0.1)

**In scope — two checks, both blockers:**
- **QW001**: a claimed execution's owning process has no heartbeat within a
  configurable `stale_after` window (default 300s) — the process is
  considered dead and the job is orphaned.
- **QW002**: a claimed execution has been held longer than a configurable
  `max_duration` (default 1800s) even though its process is still alive —
  the job is likely hung.

**Explicitly out of scope for v0.1** (deferred, not silently missing):
- Live database polling / a Rails-native runner that queries Solid Queue's
  tables directly via ActiveRecord — v0.1 operates on **already-fetched
  data** the caller supplies (mirroring the same zero-network,
  operate-on-data-you-already-have pattern used by `billing-invariant`),
  so it's testable with plain fixtures and doesn't require a live
  Postgres/Solid Queue schema to build or verify. A Rails-native adapter
  that fetches this data automatically is a natural v0.2 addition.
- Automatic requeueing/recovery of stuck jobs — v0.1 only detects and
  reports; taking action is a caller/v0.2 decision.
- Any non-Solid-Queue job backend (Sidekiq, GoodJob, etc.).

## Input shape

Two arrays of plain data mirroring Solid Queue's own table shapes:

```ruby
processes = [
  { id: 1, name: "worker-1", last_heartbeat_at: Time.parse("2026-08-20T10:00:00Z") },
  ...
]
claimed_executions = [
  { job_id: 42, process_id: 1, created_at: Time.parse("2026-08-20T09:50:00Z") },
  ...
]
```

## API

```ruby
require "queuewatchdog"

findings = QueueWatchdog.check(
  processes: processes,
  claimed_executions: claimed_executions,
  now: Time.now,          # injectable for deterministic tests
  stale_after: 300,
  max_duration: 1800,
)
# findings: Array<QueueWatchdog::Finding> (code, job_id, process_id, message)
```

## CLI

```bash
queuewatchdog check --processes processes.json --claimed claimed.json [--json]
```

Reads two JSON export files (matching the shapes above), runs the check,
exits 1 if any finding, 0 otherwise. (A caller wires their own small script
to export these two tables to JSON on a schedule — v0.1 doesn't assume a
live DB connection.)

## Architecture

- `lib/queuewatchdog/finding.rb` — `Finding` struct.
- `lib/queuewatchdog/checker.rb` — the `QueueWatchdog.check(...)` logic:
  for each claimed execution, look up its process's `last_heartbeat_at`; if
  stale, emit QW001; else if `created_at` age exceeds `max_duration`, emit
  QW002.
- `lib/queuewatchdog/cli.rb` — CLI entry point.
- `lib/queuewatchdog/render.rb` — text/JSON rendering.

## Testing

Fixture-based (plain Ruby hashes/JSON, no live DB): RSpec, covering a clean
case (no stale/hung jobs), QW001 (stale process), QW002 (hung job, process
alive), and both at once. `now` is injectable for deterministic time-based
tests, matching `crdshift`'s `today` injection pattern.

## Package identity

- **Name:** `queuewatchdog` (verified free on RubyGems and under `jay-tank`
  on GitHub at design time).
- **Ecosystem:** Ruby / RubyGems.
- **License:** MIT.
- **Local path:** `packages/ruby/queuewatchdog/`.
