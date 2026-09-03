# DETAILS

## The gap

PostgreSQL and MySQL both create an index automatically for a `PRIMARY KEY`
(and, in Postgres, for a `UNIQUE` constraint) — but **never** for a
`FOREIGN KEY` column. This is documented behavior, not a bug, but it is
routinely forgotten:

- A join filtered on the FK column does a sequential scan of the child
  table instead of an index lookup once the table is non-trivially sized.
- Far more seriously: an `ON DELETE CASCADE` (or `ON DELETE SET NULL`) on
  the referenced table forces the database to scan the *entire* child table
  for every deleted parent row, to find rows that must also be
  deleted/nulled, unless the FK column is indexed. This turns a single-row
  delete on the parent into an operation whose cost scales with the child
  table's size — a classic "why did deleting one user lock the whole table"
  incident.

This is invisible until the child table grows large enough for the
sequential scan to matter, which is exactly why it survives code review and
shows up in production months later.

## Prior art / gap analysis

This workspace already has `ddlint` (`utility/github/ddlint`), a
cross-database "unsafe migration" gate. Its ruleset (read directly from
`ddl/rules.go` in this environment) covers:

- dropping a column or table
- adding a `NOT NULL` column without a default
- `CREATE INDEX` without `CONCURRENTLY`
- a column type change
- a rename
- `ADD FOREIGN KEY` **without `NOT VALID`** — flagged because validating a
  new FK against every existing row takes a lock on both tables for the
  duration of validation (a *lock-safety* concern about how the FK is
  *added*).

**Confirmed: ddlint does NOT check whether a foreign-key column has a
covering index.** Its one FK-related rule (`reAddConstraintFK` equivalent —
literally `\bADD\s+(?:CONSTRAINT\s+\S+\s+)?FOREIGN\s+KEY\b` in
`ddl/rules.go`) is entirely about the `NOT VALID` locking concern, an
orthogonal issue to whether the FK column is indexed at all. A schema can
pass every ddlint rule (FK added with `NOT VALID`, index created with
`CONCURRENTLY`) and still leave the FK column permanently unindexed —
exactly the gap `dbindexgap` fills. This was verified by reading ddlint's
actual source in this environment, not by assumption.

A web search for a dedicated CLI that statically flags missing indexes on
foreign-key columns across raw SQL migration files did not surface an
existing, actively maintained tool doing exactly this (as opposed to
runtime advisors bundled inside an ORM, a hosted DB's built-in advisor, or
one-off lint rules inside a much larger schema-linter suite that don't
apply the composite-index leading-column nuance below). `dbindexgap`
intentionally stays a small, single-purpose, dependency-free static
analyzer over migration files themselves — no live DB connection required.

## Parsing scope — deliberately pragmatic, not a full SQL parser

`dbindexgap` uses statement-splitting plus regex/paren-matching over raw
statement text, not a full SQL AST parser. A full parser is overkill for a
single, narrow check, and this matches the pragmatic approach of this
workspace's other SQL-adjacent tooling (`ddlint`, which takes the same
regex-over-statements approach). Concretely:

**Statement splitting**: Statements are split on `;` at the top level,
skipping semicolons inside `'...'`, `"..."`, or `` `...` `` string/quoted
literals and inside `--` line comments. Block comments (`/* ... */`) are
**not** stripped — a `;` inside a block comment could incorrectly end a
statement early. This is a known limitation; migrations with semicolons
inside block comments are not supported.

**Recognized statement shapes**:
- `CREATE TABLE [IF NOT EXISTS] t (...)` — column definitions with inline
  `REFERENCES`, `PRIMARY KEY`, or `UNIQUE`, and table-level
  `PRIMARY KEY (...)`, `FOREIGN KEY (...) REFERENCES ...`, `UNIQUE (...)`,
  optionally behind a `CONSTRAINT name` prefix.
- `ALTER TABLE [IF EXISTS] [ONLY] t ADD COLUMN col ... REFERENCES ...` (and
  the same without the `COLUMN` keyword, which Postgres also accepts).
- `ALTER TABLE t ADD [CONSTRAINT name] FOREIGN KEY (col) REFERENCES ...`
- `ALTER TABLE t ADD [CONSTRAINT name] UNIQUE (...)`
- `ALTER TABLE t ADD [CONSTRAINT name] PRIMARY KEY (...)`
- `CREATE [UNIQUE] INDEX [CONCURRENTLY] [IF NOT EXISTS] name ON t (...)`

**Not recognized / out of scope for v0.1**:
- `CREATE TABLE ... LIKE`, `CREATE TABLE ... AS SELECT`.
- Functional/expression indexes as anything other than "not a plain column
  reference" — `CREATE INDEX ON t (lower(email))` will simply not register
  `email` as covered (a safe, conservative miss: it can under-cover, never
  over-cover, so it can at most cause a false DI001/DI002, never hide a
  real one).
- Rails/Django/Alembic DSL migrations (`add_reference`, `db.Column`,
  `op.create_foreign_key`, etc.) are **not** parsed — only raw embedded SQL
  inside such files (e.g. a `execute("...")` block containing real DDL)
  would be picked up, and only incidentally. This is explicitly a "best
  effort on raw SQL, no dedicated DSL support" tool, as scoped.
- Dialect-specific quirks beyond Postgres/MySQL syntax primarily targeted
  here: SQLite's `REFERENCES` handling and its historically looser FK
  enforcement, or MSSQL's bracket-quoted identifiers (`[col]`), are not
  specifically tested against and may under- or over-match.
- Identifier matching is **case-insensitive** throughout (identifiers are
  lower-cased after stripping quotes/backticks/schema-qualification),
  matching default unquoted-identifier behavior in Postgres and MySQL. A
  migration set that relies on case-sensitive quoted identifiers to
  distinguish two different columns/tables is not correctly modeled.
- A composite foreign key (`FOREIGN KEY (a, b) REFERENCES ...`) is reduced
  to tracking only its **first** listed column, consistent with the
  leading-column indexing logic below, but this means a composite FK's
  second-and-later columns are never individually checked. Composite FKs
  are rare in practice; this is a deliberate scope simplification.

## The composite-index leading-column rule (the crux correctness detail)

A B-tree index over `(a, b, c)` is only efficiently searchable as a
**prefix** of its column list: a lookup filtered on `a`, or on `(a, b)`,
can use the index; a lookup filtered on `b` alone, or `c` alone, or `(b,
c)`, generally cannot (the database would have to scan the whole index).
This is documented Postgres/MySQL B-tree behavior, not a `dbindexgap`
invention.

Consequently:

- **DI001** (blocker): a FK column that is not covered by *any* index-like
  structure (`CREATE INDEX`, `PRIMARY KEY`, `UNIQUE`) on its table, in any
  position — no evidence at all that lookups/cascades on this column are
  indexed.
- **DI002** (warning, not blocker): a FK column that *is* a member of some
  composite index/unique-constraint's column list, but **not as the first
  column**. A real index physically exists and might well be intentional
  for a different, multi-column query pattern (e.g. `(order_id, user_id)`
  built to serve `WHERE order_id = ? AND user_id = ?"`) — so this is
  flagged at lower severity/confidence than DI001, not as a hard blocker,
  and does not fail the default run (only under `--strict`).
- A FK column that is the leading column of *any* matching index-like
  structure, single- or multi-column, is fully clean — no finding.
- A self-referencing FK on the table's own primary-key column, and any FK
  column that is separately covered by a `UNIQUE` constraint or a `PRIMARY
  KEY` constraint (both of which create an implicit index in Postgres/MySQL,
  and are modeled identically to `CREATE INDEX` for coverage purposes here)
  are both correctly treated as covered and never flagged.

## Cumulative, order-independent-for-coverage schema view

Migration files are processed in filename-sorted order and every foreign
key and every index-like structure found across the *entire* file set is
collected first; DI001/DI002 evaluation then checks a FK against the full,
final set of indexes regardless of which file introduced which — because an
index added in a migration that runs *after* the FK-adding migration still
means the FK is (eventually, and by the time all migrations have run)
indexed. File/line attribution in a finding always points at the migration
that introduced the FK, since that's the actionable place to add the fix
(a new migration adding the missing index) or annotate as intentional.
