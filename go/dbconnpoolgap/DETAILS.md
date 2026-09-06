# Design details

## The gap

A database connection pool insulates an app from the cost of opening a new
TCP/TLS connection per query, but every pool implementation faces the same
hazard: a pooled connection can look perfectly healthy from the pool's own
bookkeeping (it was returned cleanly last time, it isn't marked broken) while
actually being severed at a lower network layer — a database failover, a
load-balancer VIP moving to a new backend, a NAT/firewall idle-connection
timeout, an extended network blip. The pool has no way to detect this until
a query using that connection is actually attempted, at which point it fails,
often well after the underlying event that caused it, and often
intermittently (only requests unlucky enough to be handed the stale
connection fail). Go's own `database/sql` docs and blog posts explicitly
recommend `SetConnMaxLifetime` to bound this exposure; the same mechanism —
under different names — exists in every mainstream pooling library this tool
checked (see below). None of it is set by default; every one of these
libraries defaults to "reuse a connection forever" or "no lifetime cap."

This is a narrow, well-documented, easy-to-miss gap: pool tuning guides tend
to emphasize `maxOpenConns`/`maxPoolSize`-style sizing, and a pool built with
sizing configured but no lifetime cap looks complete at a glance.

## Verified per-language mechanism (researched before building)

Each of these was confirmed against current, primary documentation before
writing any detection code — not assumed:

| Language | Library | Exact API / config key | Source |
|---|---|---|---|
| Go | `database/sql` (standard library) | `(*sql.DB).SetConnMaxLifetime(d time.Duration)` | [pkg.go.dev/database/sql](https://pkg.go.dev/database/sql), [go.dev/doc/database/manage-connections](https://go.dev/doc/database/manage-connections) |
| Python | SQLAlchemy | `pool_recycle=<seconds>` keyword argument to `create_engine(...)` | [SQLAlchemy connection pooling docs](https://docs.sqlalchemy.org/en/20/core/pooling.html) |
| Java | HikariCP | `maxLifetime` — `HikariConfig.setMaxLifetime(ms)` in code, or the `maxLifetime` property key in a properties-file/Spring (`spring.datasource.hikari.max-lifetime`) configuration | [HikariCP configuration reference](https://github.com/brettwooldridge/HikariCP), [HikariCP docs](https://deepwiki.com/brettwooldridge/HikariCP/4.1-configuration-properties-reference) |
| Node.js | node-postgres (`pg`) | `maxLifetimeSeconds` — a `Pool` constructor option | [node-postgres pool docs](https://node-postgres.com/apis/pool) |

### A note on the Node.js option

`maxLifetimeSeconds` is a real, currently-documented `pg`/`pg-pool` option,
but it is a comparatively recent addition to node-postgres compared to the
other three mechanisms, and its own issue tracker has open discussion about
its default value and edge-case documentation
(see [node-postgres#3298](https://github.com/brianc/node-postgres/issues/3298)).
It is still included in v0.1 because it is the real, correctly-named,
shipping option — not a proposal — but it is worth knowing this is the
newest and least battle-tested mechanism of the four.

### Language/library considered and deliberately NOT covered in v0.1

- **mysql2 (Node.js)** — researched specifically because the task called
  for verifying whether `pg`'s option had a mysql2 equivalent. It does not:
  mysql2's pool options cover `connectionLimit`, `waitForConnections`,
  `enableKeepAlive`/`keepAliveInitialDelay`, but there is no first-class
  "maximum connection age" setting. Rather than invent one, mysql2 pools are
  simply not scanned by dbconnpoolgap v0.1. (A `new Pool(...)` construction
  from mysql2 looks syntactically different enough — `mysql.createPool(...)`,
  not `new Pool(...)` — that it would not be matched by the node-postgres
  pattern anyway.)
- **Ruby, PHP, Rust** — out of scope for v0.1; not researched. A future
  version should verify each language's dominant pooling library the same
  way before adding it (e.g. Rails' `ActiveRecord` connection pool, PHP's
  various PDO pooling wrappers, Rust's `sqlx`/`deadpool`) rather than
  guessing at a plausible-sounding option name.

## v0.1 scope: what counts as a "construction site"

Recognized construction call shapes (regex, single-line, capturing the pool
variable name where the construction assigns one):

| Language | Construction pattern |
|---|---|
| Go | `<var>, <err> := sql.Open(...)` (or `=`) |
| Python | `<var> = create_engine(...)` |
| Java | `<var> = new HikariConfig()` or `<var> = new HikariDataSource(...)` |
| Node.js | `const/let/var <var> = new Pool({...})` (node-postgres) |

## Proximity heuristic (the exact scope check, honestly)

dbconnpoolgap does **not** parse an AST, does not track function/block
boundaries, and does not verify the setting is applied to the *same*
variable as the construction. Instead, for every construction site, it
scans a **fixed forward window of `proximityWindow` (40) lines in the same
file**, starting at the construction line itself, and checks whether the
exact verified setting pattern (table above) appears as plain text anywhere
in that window. If it does, the pool is considered configured; if not,
DP001 fires.

This is a deliberate v0.1 trade-off, the same kind flagstale (a sibling tool
in this project) makes for its own text-pattern matching:

- **Why a fixed line window instead of function-boundary parsing**: function
  boundaries differ enough across Go (braces), Python (indentation), and
  Java (braces, but often with far more surrounding boilerplate) that a
  correct, shared implementation would need close to a real parser per
  language. A fixed window is honest, simple, and — since most real pool
  setup code configures sizing and lifetime within a handful of lines of
  construction — catches the overwhelmingly common real-world shape.
- **Known false negative**: a max-lifetime setting applied far from
  construction (more than 40 lines later in the same file, or in a totally
  different file/module that later calls a setter on the returned pool
  object) will not be found, and dbconnpoolgap will report DP001 even
  though the setting is actually present elsewhere. Keep pool construction
  and its full configuration close together in one place to get an
  accurate result — which is good practice regardless.
- **Known false positive**: if a file constructs *two* separate pools close
  together and only one of them sets the max-lifetime setting, both
  construction sites currently see the setting in-window and are considered
  clean, even if it was intended for only one of them. dbconnpoolgap does
  not verify the setting call is made *on the same pool variable* as the
  construction — this is a real limitation of the text-matching approach,
  documented here rather than silently assumed away.
- **Known false negative on Go**: if `SetConnMaxLifetime` is called on a
  `*sql.DB` returned from a helper function (not directly from `sql.Open`
  in the same file), the construction site itself won't be recognized at
  all, since dbconnpoolgap only recognizes `sql.Open(...)` call sites, not
  every function that could plausibly return a `*sql.DB`.

## Why only one finding type (DP001), not DP002

The task description offered DP002 as an optional second tier: a
max-lifetime setting present but set to a "suspiciously long" value. This
was investigated and deliberately **not implemented in v0.1**: the four
mechanisms use different units and shapes at the source-text level —
`time.Duration` arithmetic expressions in Go (`30 * time.Minute`, `time.Hour`,
a bare variable, a `time.Duration(N)` cast), a plain integer of seconds in
SQLAlchemy, milliseconds in HikariCP, and seconds in `pg`. Reliably parsing
an arbitrary Go duration *expression* (as opposed to a literal) with regex
alone is exactly the kind of guesswork this project avoids; a naive
seconds/milliseconds threshold would misfire constantly on Go's
`N * time.Hour` shape or a value built from a config constant rather than a
literal. Rather than invent a fragile heuristic and call it a real check,
v0.1 ships only the unambiguous case: no setting detected at all (DP001).
A future version could revisit DP002 with a real per-language literal
parser once the value is reliably extractable.

## Output

Findings are sorted by file, then line, then code for deterministic output
in both text and `--json` modes (`report.go`). `--json` always emits a JSON
array, even when empty (`[]`), for straightforward CI parsing.

## Exit codes

`main.go`'s `run` returns 2 for any usage/IO error, including the directory
existing but containing **zero recognized source files** (`.go`, `.py`,
`.java`, `.js`/`.ts`/`.jsx`/`.tsx`) — distinct from a directory that *does*
contain recognized files but no pool construction sites at all, which is a
clean run (exit 0), since there is nothing to flag.
