# queuewatchdog — Design Details

## Why this exists

Rails 8's default job backend, Solid Queue, has a documented,
maintainer-acknowledged blind spot: no built-in way to detect a job claimed
by a worker process whose heartbeat has since gone stale (the process
died), or a job claimed far longer than expected (it's hung). There's an
open GitHub issue on `rails/solid_queue` requesting exactly this. Existing
ecosystem tools (`solid_queue_monitor`, `mission_control-jobs`) are passive
dashboards for a human to look at — not an active watchdog that detects and
flags stuck/orphaned jobs on its own.

## Architecture

- `lib/queuewatchdog/finding.rb` — `Finding`, a keyword-init `Struct` with
  `code`, `job_id`, `process_id`, `message`, and a `#to_h` for rendering.
- `lib/queuewatchdog/checker.rb` — the actual check. For each claimed
  execution: look up its process by `process_id`. If the process is
  missing entirely, or its `last_heartbeat_at` is older than `stale_after`
  seconds relative to `now`, emit **QW001**. Otherwise, if the claim's
  `created_at` age exceeds `max_duration`, emit **QW002**. A claim can only
  ever produce one finding — QW001 takes priority over QW002 when both
  conditions technically hold, since a dead process is the more urgent
  signal.
- `lib/queuewatchdog/render.rb` — plain-text and JSON rendering of a
  findings array, shared by the CLI's default and `--json` modes.
- `lib/queuewatchdog/cli.rb` — the `queuewatchdog check` subcommand: parses
  `--processes`/`--claimed` JSON file paths (plus optional
  `--stale-after`/`--max-duration`/`--json`), loads them, runs the check,
  prints, and returns the process exit code (0 clean, 1 findings, 2 usage
  error).
- `exe/queuewatchdog` — the thin executable entry point that requires the
  library and calls `QueueWatchdog::CLI.run(ARGV)`.

## Checks

- **QW001** — a claimed execution's owning process has no heartbeat within
  `stale_after` seconds of `now` (default 300s), or references a
  `process_id` with no matching process record at all. Either way, there's
  no evidence the process is alive, so the job is orphaned.
- **QW002** — a claimed execution has been held longer than `max_duration`
  seconds (default 1800s) even though its process's heartbeat is current.
  The process is alive but the job is likely hung.

## Determinism

`now` is an injectable keyword argument (defaulting to `Time.now`),
matching the `today`-injection pattern used elsewhere in this workspace's
packages (e.g. `crdshift`). This makes every check callable with a fixed
clock, so tests are exact and reproducible rather than racing the real
wall clock.

## Package layout

Standard Ruby gem layout, `exe/` (not `bin/`) per gem convention, referenced
via `spec.bindir = "exe"` in the gemspec:

```
queuewatchdog/
  lib/queuewatchdog.rb          # top-level require, QueueWatchdog.check entry point
  lib/queuewatchdog/            # finding, checker, cli, render, version
  exe/queuewatchdog             # CLI executable
  spec/                         # RSpec suite + JSON fixtures
  docs/USAGE.md                 # full API/CLI reference
```

## Testing

Fixture-based, zero network/database: RSpec covering the clean case (no
findings), QW001 (stale process and unknown process_id), QW002 (hung job,
process alive), both at once, QW001-priority-over-QW002 on a single claim,
the `stale_after` boundary, and `now`-injection determinism. The CLI is
exercised end-to-end against JSON fixture files in `spec/fixtures/`,
checking both text and `--json` output and all three exit codes (0, 1, 2).

## Explicitly out of scope for v0.1

- A Rails-native adapter that queries Solid Queue's tables directly via
  ActiveRecord (v0.1 operates only on data the caller already fetched).
- Automatic requeueing or recovery of stuck jobs — detection and reporting
  only.
- Any non-Solid-Queue job backend (Sidekiq, GoodJob, etc.).
