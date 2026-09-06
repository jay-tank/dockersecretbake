# readreplicalaggap

Static analyzer that flags a **write to a primary database connection**
immediately followed, in the same function, by a **read of the same data
from a read replica** -- the classic read-after-write replication-lag bug.

Read replicas typically lag the primary by some (often small, but nonzero)
amount. Code that writes to the primary and then immediately reads the same
row back from a replica can get stale or missing data -- and because the lag
is usually small, this bug tends to pass locally and only manifest
intermittently, under load, in production. `readreplicalaggap` parses your
source with Python's `ast` module (it never imports or executes your code)
and flags this shape before it ships.

```python
Order.objects.create(id=order_id, **payload)          # write to primary
order = Order.objects.using("replica").get(id=order_id)  # read of the SAME row, from a replica
```

## Install

```bash
pip install readreplicalaggap
```

## Usage

```bash
readreplicalaggap path/to/file.py
readreplicalaggap path/to/project/          # recurses *.py
readreplicalaggap --json path/to/project/
readreplicalaggap --strict path/to/project/  # also fail on RR002 warnings
```

Exit codes: `0` clean, `1` at least one RR001 blocker (or an RR002 warning
with `--strict`), `2` usage error (no Python files found, syntax error).

## What it detects

- **RR001** (blocker): a write to what looks like the primary connection,
  followed within the same function by a read of the same model/table from
  what looks like a read replica, with no lag-handling call
  (`time.sleep`, `wait_for_replica()`, etc.) in between.
- **RR002** (warning): the same shape, but the "same target" match is
  low-confidence (a non-literal table name, or a similar-but-not-identical
  name) -- worth a human glance rather than a confident blocker.

Recognized patterns include Django's default-manager writes
(`.save()`/`.create()`/`.update()`/`.delete()`) paired with
`.using("replica")`-qualified reads, SQLAlchemy-style `session.add()` /
`.commit()`, and raw connection objects named by convention
(`primary_db`/`replica_db`, `write_conn`/`read_conn`).

See [DETAILS.md](DETAILS.md) for the exact detection heuristic, its
proximity window, and its documented false-positive/false-negative surface,
and [docs/USAGE.md](docs/USAGE.md) for full CLI usage and examples.

## Why

This is a well-documented architectural gotcha (Django and Rails
documentation, and countless engineering blog posts, all warn about
read-after-write replica lag), but as of this writing there is no dedicated
static analysis CLI that flags this specific write-then-read-same-data
pattern in source code -- the tooling that exists is either generic linting
or runtime lag monitoring/routing (e.g. Django database routers), not static
detection of the bug shape itself. See DETAILS.md for the honest comparison.

## License

MIT
