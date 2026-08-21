# migrationfork

A zero-configuration, zero-database-connection static analyzer that detects
**forked**, **cyclic**, or **dangling** database migration histories —
Alembic (SQLAlchemy) and Django — before you run them.

`migrationfork` parses migration files with Python's `ast` module only. It
never imports, executes, or connects to anything: no `alembic.ini`, no
`env.py`, no database, no configured Django settings module. That makes it
usable in a pre-commit hook or a CI job that scans a PR's migration files in
isolation, even on a bare checkout.

## Why

Both Alembic and Django encode a dependency chain between migration files:

- Alembic: each revision file declares `revision = "<this>"` and
  `down_revision = "<parent>"`.
- Django: each migration's `Migration` class declares
  `dependencies = [("app", "<parent_migration>"), ...]`.

If two different migration files declare the **same parent**, that's a
fork: Alembic will refuse to run with "Multiple heads", and Django's
dependency resolution becomes ambiguous ("Conflicting migrations detected"
or non-deterministic ordering across CI runners). Both problems are usually
only discovered at run time — after two branches with independent migrations
get merged. `migrationfork` finds this by reading the files, before you ever
run `alembic upgrade head` or `manage.py migrate`.

See [DETAILS.md](DETAILS.md) for the full gap analysis, including an honest
comparison against Alembic's own `alembic heads --resolve-dependencies`.

## Install

```bash
pip install migrationfork
```

## Usage

```bash
# Scan an Alembic versions/ directory
migrationfork path/to/alembic/versions

# Scan a Django project root (recurses into every <app>/migrations/)
migrationfork path/to/django/project

# JSON output, for tooling
migrationfork path/to/versions --json

# Also fail on MF003 (dangling parent) warnings
migrationfork path/to/versions --strict
```

Exit codes: `0` = clean, `1` = blocker finding(s) present (or `--strict` and
a warning is present), `2` = usage error (bad path, bad arguments).

See [docs/USAGE.md](docs/USAGE.md) for the full CLI reference, finding
codes, and CI / pre-commit integration examples.

## What it checks

| Code  | Severity | Meaning |
|-------|----------|---------|
| MF001 | blocker  | Two or more migration files declare the same parent revision/dependency (a fork). |
| MF002 | blocker  | A cycle exists in the migration dependency graph. |
| MF003 | warning  | A migration declares a parent that isn't present anywhere in the scanned set. |

## License

MIT — see [LICENSE](LICENSE).
