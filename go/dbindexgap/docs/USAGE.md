# Usage

```
dbindexgap scan <migration-dir-or-file.sql> [--json] [--strict]
```

## Arguments

- `<migration-dir-or-file.sql>` — a directory containing `.sql` migration
  files (scanned in filename-sorted order), or a single `.sql` file.

## Flags

- `--json` — emit findings as an indented JSON array instead of the default
  human-readable text report.
- `--strict` — also fail (exit `1`) when only DI002 (warning-severity)
  findings are present. By default only DI001 (blocker) findings cause a
  non-zero exit.

## Exit codes

| Code | Meaning |
| ---- | ------- |
| 0    | Clean — no DI001 findings (and no DI002 findings if `--strict`). |
| 1    | At least one DI001 blocker finding (or a DI002 finding under `--strict`). |
| 2    | Usage error — path not found, or no `.sql` files found at the given path. |

## Examples

Scan a migrations directory:

```bash
dbindexgap scan ./db/migrations
```

Scan a single migration file:

```bash
dbindexgap scan ./db/migrations/0032_add_orders_table.sql
```

Machine-readable output for CI:

```bash
dbindexgap scan ./db/migrations --json
```

Fail the build on DI002 warnings too:

```bash
dbindexgap scan ./db/migrations --strict
```

## CI integration

```yaml
- name: Check for unindexed foreign keys
  run: |
    go install github.com/jay-tank/dbindexgap@latest
    dbindexgap scan ./db/migrations
```

A non-zero exit fails the job automatically. Use `--json` and pipe to your
own report formatter if you want the findings surfaced somewhere other than
raw CLI text.

## Sample output

Text (default):

```
Found 1 finding(s):

  [DI001] (blocker) 002_create_orders_unindexed_fk.sql:1: foreign key orders.user_id
  references users but has no covering index anywhere in the scanned migrations —
  Postgres/MySQL do NOT automatically index foreign-key columns, so joins on
  orders.user_id and ON DELETE CASCADE from users will full-scan orders
```

JSON (`--json`):

```json
[
  {
    "code": "DI001",
    "severity": "blocker",
    "message": "foreign key orders.user_id references users but has no covering index anywhere in the scanned migrations — ...",
    "table": "orders",
    "column": "user_id",
    "file": "002_create_orders_unindexed_fk.sql",
    "line": 1
  }
]
```

See [DETAILS.md](../DETAILS.md) for exactly what SQL statement shapes are
recognized and the composite-index leading-column logic that distinguishes
DI001 from DI002.
