# Examples

Fixture migration trees used by the integration tests (`tests/test_cli_integration.py`)
and useful as a manual sanity check of the CLI.

- `alembic_clean/versions/` -- a clean, linear Alembic history. `migrationfork` reports
  no findings.
- `alembic_fork/versions/` -- two Alembic revisions (`bbb222`, `ccc333`) both set
  `down_revision = "aaa111"`, simulating two PRs merged independently. Triggers MF001.
- `alembic_cycle/versions/` -- `aaa111 -> ccc333 -> bbb222 -> aaa111`, a cycle
  introduced by a typo'd `down_revision`. Triggers MF002.
- `django_fork/myapp/migrations/` -- `0002_add_name.py` and `0002_add_price.py` both
  depend on `("myapp", "0001_initial")`, simulating two branches adding a migration
  with the same next number. Triggers MF001.
- `django_missing/myapp/migrations/` -- `0001_initial.py` depends on
  `("otherapp", "0003_squashed_state")`, which isn't present in this fixture tree
  (it lives in another app/repo not included in the scan). Triggers MF003 (warning
  only, non-blocking by default).

Try it yourself after installing the package:

```bash
migrationfork examples/alembic_fork/versions
migrationfork examples/alembic_cycle/versions
migrationfork examples/django_fork
migrationfork examples/django_missing --strict
migrationfork examples/alembic_clean/versions
```
