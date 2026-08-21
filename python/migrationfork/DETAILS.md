# DETAILS

## The gap this fills

Both Alembic and Django already have first-party ways to look for the exact
problem `migrationfork` targets: multiple heads / conflicting migrations.

- **Alembic**: `alembic heads` (and `alembic heads --resolve-dependencies`)
  will show you every head, and if there is more than one, that is your
  fork. `alembic history` and `alembic branches` give more detail.
- **Django**: `python manage.py makemigrations --check --dry-run` exits
  non-zero both when models have drifted from migrations *and* when there
  are multiple "leaf" migrations in an app (the "Conflicting migrations
  detected" case).

These are good tools and `migrationfork` does not replace them. What it adds
is that both of the above require a **fully configured, runnable
environment**:

- `alembic heads` needs a valid `alembic.ini` pointing at a real `env.py`,
  which typically imports your application's `Base.metadata`/models and
  often a real (or at least reachable) database URL, depending on how
  `env.py` is written. It does not work against a directory of `.py` files
  alone, e.g. a shallow checkout in a CI job that only touched
  `migrations/`.
- `python manage.py makemigrations --check` needs `DJANGO_SETTINGS_MODULE`
  set to an importable settings module, every `INSTALLED_APPS` entry
  importable, and the full Django app registry loaded. If any unrelated app
  in the project fails to import (missing extra dependency, misconfigured
  setting, a stale merge in an unrelated app), the whole check fails to run
  at all -- even though the actual thing you wanted to check (does this one
  app's migration history fork?) has nothing to do with that failure.

`migrationfork`'s value is being usable in the gap before that environment
exists or when you deliberately don't want to build one for this check:

- A pre-commit hook that runs on `git diff` of only the touched
  `migrations/` directory, with no virtualenv containing the full
  application installed.
- A CI job on a PR from a fork/bot where you don't want to load secrets or
  spin up a database just to validate migration file hygiene.
- A monorepo where the Django settings module or Alembic `env.py` lives in
  a different service than the one whose migrations changed.
- Any case where you want a sub-second, zero-dependency, zero-side-effect
  check that only reads `.py` files with `ast.parse` -- never `exec`,
  `import`, or a live connection.

It intentionally trades completeness for that independence. See
"What is NOT covered" below for the real cost of that trade-off.

## How it works

1. `scanner.py` walks the given directory recursively. For every `.py`
   file, it is read as **text**, never imported.
2. `alembic_parser.py` looks for a top-level `revision = "..."` assignment
   via `ast`. If found, it also reads `down_revision` (a string, `None`, or
   a tuple/list of strings for Alembic merge revisions).
3. `django_parser.py` looks for a `class Migration:` with a `dependencies =
   [...]` list of `(app_label, migration_name)` tuples, and infers the
   migration's own app label from its parent directory name
   (`<app>/migrations/<file>.py`).
4. `graph.py` builds the dependency graph from every parsed node and
   reports:
   - **MF001** (blocker): two or more migrations declare the same parent.
     For Alembic this is checked globally (Alembic has one linear/branching
     history). For Django this is scoped to migrations within the **same
     app** as the shared parent -- two different apps legitimately
     depending on the same shared migration is normal DAG fan-out, not a
     fork, and flagging it would be a constant false positive.
   - **MF002** (blocker): a cycle in the full dependency graph (checked
     across all apps, since a cycle is never legitimate regardless of app
     boundaries).
   - **MF003** (warning): a migration references a parent that isn't
     present anywhere in the scanned set. This is expected and harmless for
     a partial scan (e.g. scanning one app's `migrations/` folder when its
     first migration depends on another app you didn't include), so it
     never fails the run unless `--strict` is passed.

## What is NOT covered

This is a static, single-purpose tool. It does not, and cannot, replace
running your actual migration tooling. Known gaps:

- **No model/schema drift detection.** `migrationfork` never looks at your
  ORM models, so unlike `makemigrations --check` it cannot tell you that a
  migration is *missing* for a model change. It only looks at the
  relationships already encoded between existing migration files.
- **Django `run_before`.** Django migrations can also declare
  `run_before = [(app, name)]`, which affects ordering independently of
  `dependencies`. `migrationfork` does not read `run_before` at all in
  v0.1, so a fork or ordering issue that only manifests through
  `run_before` will not be detected.
- **Squashed migrations.** Django's `replaces = [...]` list on a squashed
  migration changes how the dependency graph is really interpreted at
  migrate time (the replaced migrations are treated as satisfied once the
  squashed one is applied). `migrationfork` treats a squashed migration
  like any other node and does not special-case `replaces`, so its parent
  graph around a squash may not exactly mirror Django's real resolution.
- **No database state.** Everything here is about the *files*. Whether
  those migrations have actually been applied to any given database,
  partially or fully, is out of scope -- this tool answers "is this
  history internally consistent", not "is this database up to date".
- **Alembic dynamic `down_revision`.** A small minority of Alembic setups
  compute `down_revision` dynamically (e.g. reading a file, or via a
  helper function) instead of a literal string/tuple. `migrationfork` only
  understands literal `ast.Constant` string values (and literal
  tuples/lists of them); a computed value is treated as "no parent" for
  that file since it cannot be resolved by any means without executing
  code, which this tool deliberately never does.
- **Not a linter for migration *content*.** It says nothing about
  destructive operations, missing indexes, non-atomic DDL, or any other
  migration-quality concern -- only about the shape of the dependency
  graph.

If any of the above matter for your workflow, run the framework's own
tooling (`alembic heads`, `makemigrations --check`) in addition to
`migrationfork`, not instead of it.
