# Usage

## Installation

```bash
pip install readreplicalaggap
```

For local development (editable install with test dependencies):

```bash
pip install -e ".[dev]"
```

## Command-line

```
usage: readreplicalaggap [-h] [--json] [--strict] paths [paths ...]

Detect a write to a primary DB connection immediately followed, in the same
function, by a read of the same data from a read replica -- the classic
replication-lag read-after-write bug.

positional arguments:
  paths       Python files or directories to scan

options:
  -h, --help  show this help message and exit
  --json      Emit findings as JSON
  --strict    Also exit non-zero (1) when only RR002 (warning) findings are present
```

### Scanning a single file

```bash
readreplicalaggap orders/services.py
```

### Scanning a directory (recursive)

```bash
readreplicalaggap orders/
```

### JSON output (for CI integration / tooling)

```bash
readreplicalaggap --json orders/
```

Each finding is emitted as an object:

```json
{
  "code": "RR001",
  "severity": "blocker",
  "filename": "orders/services.py",
  "line": 4,
  "col": 13,
  "message": "read of 'Order' from a replica connection follows a write to 'Order' on the primary at line 3, with no lag-handling call in between -- the replica may not yet reflect the write (replication-lag bug)",
  "function": "create_and_fetch_order"
}
```

### Strict mode

By default, RR002 (low-confidence) findings are printed but do not affect
the exit code. Pass `--strict` in CI if you want RR002 findings to fail the
build as well:

```bash
readreplicalaggap --strict orders/
```

## Exit codes

| Code | Meaning |
| ---- | ------- |
| 0    | No RR001 findings (and no RR002 findings, or `--strict` not passed) |
| 1    | At least one RR001 finding, or an RR002 finding with `--strict` |
| 2    | Usage error: no Python files found under the given paths, or a file failed to parse (syntax error) |

## Fixing a finding

1. **Add an explicit delay/lag check** between the write and the read, e.g.
   `wait_for_replica()`, `check_replication_lag()`, or `time.sleep(...)` --
   any of these are recognized and clear the finding.
2. **Read from the primary instead**, when you need read-your-writes
   consistency: `Model.objects.using("default").get(...)` instead of
   `.using("replica")`.
3. **Accept eventual consistency deliberately** by refactoring the read so
   it is not immediately adjacent to the write (e.g. move it out of the
   request/response cycle into an async task), or by wrapping it in a
   function whose name signals the decision (e.g. `read_eventually(...)`
   is not itself special-cased, but restructuring away from the "same
   function, few statements later" shape is the honest fix if the lag is
   truly acceptable).

See [DETAILS.md](../DETAILS.md) for exactly what is and is not detected.
