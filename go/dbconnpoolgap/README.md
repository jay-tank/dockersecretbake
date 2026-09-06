# dbconnpoolgap

Find database connection pool construction sites with no maximum
connection-lifetime setting configured.

A connection pool can look perfectly healthy from its own bookkeeping while
one of its pooled connections has actually gone stale underneath it — a
database failover, a load-balancer reconnect, an idle NAT/firewall timeout,
an extended network blip. Nothing detects this until a query using that
connection is attempted and fails, often well after (and unrelated in time
to) the event that caused it. Every mainstream pooling library ships a
setting to bound how long a connection may be reused specifically to guard
against this — and none of them enable it by default. dbconnpoolgap
statically greps your source for pool construction call sites and flags the
ones missing this setting, with the exact, verified config name to set.

## What it checks (v0.1)

- **DP001** (blocker) — a connection pool is constructed with no
  max-lifetime-equivalent setting detected nearby. The finding message names
  the exact, verified option to set for that pool's language/library.

See [DETAILS.md](DETAILS.md) for why v0.1 ships only one finding type, and
the research behind the exact option names below.

## What it scans

| Language | Library | Construction recognized | Setting checked (verified name) |
|---|---|---|---|
| Go | `database/sql` (standard library) | `sql.Open(...)` | `SetConnMaxLifetime(time.Duration)` |
| Python | SQLAlchemy | `create_engine(...)` | `pool_recycle=<seconds>` |
| Java | HikariCP | `new HikariConfig()` / `new HikariDataSource(...)` | `maxLifetime` (`setMaxLifetime(...)`) |
| Node.js | node-postgres (`pg`) | `new Pool({...})` | `maxLifetimeSeconds` |

This is intentionally a small, honest set verified via each library's own
current documentation — not a guess, and not exhaustive. mysql2 (Node.js)
was researched and found to have no equivalent first-class option, so it is
deliberately not covered; see [DETAILS.md](DETAILS.md) for the full
per-language research and known limits of the text-pattern matching
approach (a fixed proximity window, not a real parser).

## Install

```sh
go install github.com/jay-tank/dbconnpoolgap@latest
```

## Usage

```sh
dbconnpoolgap scan ./src
dbconnpoolgap scan ./src --json
```

Exit codes: `0` clean, `1` at least one DP001 finding, `2` usage/IO error
(directory not found, or no recognized source files under it). See
[docs/USAGE.md](docs/USAGE.md) for CI wiring and how to read findings.

## Scope

dbconnpoolgap reads plain source files under a directory (skipping `.git`,
`node_modules`, `vendor`, `__pycache__`, `target`) and looks for a small,
documented set of pool-construction call shapes across four languages. It
does no AST parsing and does not track function/block scope — it checks a
fixed line window after each construction site for the exact verified
setting name. See [DETAILS.md](DETAILS.md) for the exact heuristic and its
honest limits.

## License

MIT — see [LICENSE](LICENSE).
