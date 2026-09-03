# dbindexgap

A static analyzer for raw SQL migration files that flags foreign-key columns
with no covering index — a real, widely-underappreciated database gotcha.

PostgreSQL and MySQL do **not** automatically create an index on a
foreign-key column (unlike the primary-key side, which is always indexed).
An unindexed FK column causes slow joins and, critically, slow or
full-table-scan `ON DELETE CASCADE` operations: every cascade delete on the
parent table has to scan the child table for matching rows without an index.
This is invisible in development and small tables, and becomes a real
incident once a table grows large enough to matter.

`dbindexgap` scans a directory of `.sql` migration files, in filename-sorted
order, and builds a **cumulative** view of the schema — a foreign key added
in one migration and indexed in a later one is correctly recognized as
covered, not flagged.

## Install

```bash
go install github.com/jay-tank/dbindexgap@latest
```

Or build from source:

```bash
CGO_ENABLED=0 go build -o dbindexgap .
```

## Usage

```bash
dbindexgap scan ./migrations
dbindexgap scan ./migrations --json
dbindexgap scan ./migrations --strict   # also fail (exit 1) on DI002 warnings
```

See [docs/USAGE.md](docs/USAGE.md) for full CLI reference and
[DETAILS.md](DETAILS.md) for exactly what SQL shapes are recognized, the
prior-art gap analysis, and known scope limitations.

## Findings

| Code  | Severity | Meaning |
| ----- | -------- | ------- |
| DI001 | blocker  | A foreign-key column has no covering index anywhere in the scanned migration set. |
| DI002 | warning  | A foreign-key column is covered only as a non-leading column of a composite index — too weak a guarantee to rely on for lookups/cascades on that column alone. |

Exit codes: `0` clean, `1` DI001 present (or DI002 present with `--strict`),
`2` usage error (path not found, no `.sql` files found).

## Example

```sql
-- 001_create_users.sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email TEXT UNIQUE NOT NULL
);

-- 002_create_orders_unindexed_fk.sql
CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    total NUMERIC(10,2) NOT NULL
);
```

```
$ dbindexgap scan examples/
Found 1 finding(s):

  [DI001] (blocker) 002_create_orders_unindexed_fk.sql:1: foreign key orders.user_id
  references users but has no covering index anywhere in the scanned migrations —
  Postgres/MySQL do NOT automatically index foreign-key columns, so joins on
  orders.user_id and ON DELETE CASCADE from users will full-scan orders
```

Adding a migration with `CREATE INDEX CONCURRENTLY idx_orders_user_id ON
orders (user_id);` clears the finding — see `examples/003_fix_add_index.sql`.

## Why this and not a full SQL parser?

`dbindexgap` uses pragmatic, statement-shape regex/text parsing rather than
a full SQL AST. This matches this workspace's other SQL-adjacent static
analyzers and keeps the tool dependency-free and easy to audit. See
DETAILS.md for the exact scope this implies.

## License

MIT — see [LICENSE](LICENSE).
