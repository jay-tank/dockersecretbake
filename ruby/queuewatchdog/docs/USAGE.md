# queuewatchdog — Usage

## Library API

```ruby
require "queuewatchdog"

findings = QueueWatchdog.check(
  processes: processes,
  claimed_executions: claimed_executions,
  now: Time.now,       # optional, defaults to Time.now
  stale_after: 300,     # optional, seconds
  max_duration: 1800,   # optional, seconds
)
```

### Input shapes

`processes` — an array of hashes, each with:

| key                 | type   | description                          |
|---------------------|--------|--------------------------------------|
| `:id`                | Object | process identifier (matches `:process_id` on a claim) |
| `:name`              | String | worker name (unused by the checks, carried for context) |
| `:last_heartbeat_at` | `Time` | timestamp of the process's last heartbeat |

`claimed_executions` — an array of hashes, each with:

| key           | type   | description                              |
|---------------|--------|-------------------------------------------|
| `:job_id`      | Object | job identifier                            |
| `:process_id`  | Object | the process that currently holds the claim|
| `:created_at`  | `Time` | when the claim was created                |

These mirror Solid Queue's own `solid_queue_processes` and
`solid_queue_claimed_executions` tables — export them however suits your
app (Rake task, Rails console script, scheduled job) into these shapes.

### Return value

An `Array<QueueWatchdog::Finding>`. Each `Finding` has:

- `code` — `"QW001"` or `"QW002"`
- `job_id`
- `process_id`
- `message` — human-readable description
- `#to_h` — plain hash of the above four keys

## CLI

```bash
queuewatchdog check --processes processes.json --claimed claimed.json [options]
```

Options:

- `--processes FILE` (required) — JSON array matching the `processes` shape above, with `last_heartbeat_at` as an ISO-8601 string.
- `--claimed FILE` (required) — JSON array matching the `claimed_executions` shape above, with `created_at` as an ISO-8601 string.
- `--stale-after SECONDS` (default 300)
- `--max-duration SECONDS` (default 1800)
- `--json` — emit `{"findings": [...]}` instead of plain text.

### Exit codes

- `0` — no findings.
- `1` — one or more findings.
- `2` — usage error (missing/invalid options, unknown subcommand).

### Example JSON input

`processes.json`:

```json
[
  { "id": 1, "name": "worker-1", "last_heartbeat_at": "2026-08-20T11:59:50Z" },
  { "id": 2, "name": "worker-2", "last_heartbeat_at": "2026-08-20T11:40:00Z" }
]
```

`claimed.json`:

```json
[
  { "job_id": 42, "process_id": 2, "created_at": "2026-08-20T11:50:00Z" }
]
```

```bash
$ queuewatchdog check --processes processes.json --claimed claimed.json
queuewatchdog: 1 finding(s)
[QW001] job 42 is claimed by process 2, whose last heartbeat was 1200s ago (stale_after=300s)

$ echo $?
1
```

With `--json`:

```bash
$ queuewatchdog check --processes processes.json --claimed claimed.json --json
{"findings":[{"code":"QW001","job_id":42,"process_id":2,"message":"job 42 is claimed by process 2, whose last heartbeat was 1200s ago (stale_after=300s)"}]}
```

## Scheduling it

queuewatchdog does not connect to your database itself. A typical setup is
a small script (Rake task, scheduled job) that exports the two Solid Queue
tables to JSON, then runs `queuewatchdog check` against the export on a
cron schedule or in CI, alerting on a non-zero exit code.
