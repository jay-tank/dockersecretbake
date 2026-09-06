# Usage

## CLI

```sh
dbconnpoolgap scan <source-dir> [--json]
```

`<source-dir>` is walked recursively; `.git`, `node_modules`, `vendor`,
`__pycache__`, and `target` directories are skipped automatically. Files are
recognized by extension: `.go`, `.py`, `.java`, `.js`, `.jsx`, `.ts`, `.tsx`.

## Exit codes

| Code | Meaning |
|------|---------|
| 0    | No findings — either no pool constructions detected, or every one detected has a max-lifetime setting nearby |
| 1    | At least one DP001 finding (a pool construction with no max-lifetime setting detected) |
| 2    | Usage error, source directory not found/not a directory, or the directory contains zero recognized source files |

## CI wiring (GitHub Actions)

```yaml
- name: Check for connection pools missing max-lifetime
  run: |
    go install github.com/jay-tank/dbconnpoolgap@latest
    dbconnpoolgap scan ./src
```

A non-zero exit fails the job on any DP001 finding. Use `--json` to archive
findings as a build artifact.

## Interpreting a DP001 finding

Each finding names the pool variable (where recognized), the language/
library, and the exact config option to set:

```
[DP001] (blocker) src/db.go:7: "db" has no maximum-connection-lifetime
setting configured (Go database/sql) — connections can silently go stale
after a database failover, load-balancer reconnect, or network blip, and
the pool has no way to detect this until a query using one actually fails;
set SetConnMaxLifetime(d time.Duration) to bound how long a pooled
connection can be reused
```

Fix it by calling the named setting near the construction site, e.g. for
Go: `db.SetConnMaxLifetime(30 * time.Minute)`. Pick a value comfortably
shorter than any load balancer, firewall, or database-side idle/connection
timeout in front of the pool.

## Try it against the bundled example

```sh
git clone https://github.com/jay-tank/dbconnpoolgap
cd dbconnpoolgap
go run . scan examples/src --json
```

This reports two DP001 findings — one in `examples/src/db.go` (Go) and one
in `examples/src/app.py` (Python) — while `examples/src/PoolClean.java` and
`examples/src/server.js` are both clean (each already sets the language's
verified max-lifetime option), demonstrating both the flagged and clean
cases across four languages.

## Known limitation: fixed proximity window, not a parser

dbconnpoolgap checks a fixed 40-line window forward of each construction
site for the setting, rather than parsing function/block boundaries. A
setting applied further away in the same file, or via a setter call on a
pool object returned from a helper function, will not be found. See
DETAILS.md for the full list of known false positive/negative cases. Keep
pool construction and its full configuration (sizing and lifetime) close
together to get an accurate result.
