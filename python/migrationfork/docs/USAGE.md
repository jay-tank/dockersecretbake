# Usage

## Command line

```
migrationfork <path> [--json] [--strict]
```

- `<path>` -- a directory to scan recursively. Point it at an Alembic
  `versions/` directory, a single Django app's `migrations/` directory, or a
  project root containing several `<app>/migrations/` directories -- both
  formats are auto-detected per file and can coexist in one scan.
- `--json` -- emit machine-readable JSON instead of text (see below).
- `--strict` -- also exit `1` if any MF003 (dangling reference) warnings were
  found. Off by default because a partial-directory scan legitimately
  produces MF003s that don't indicate a real problem.

### Exit codes

| Code | Meaning |
|------|---------|
| `0`  | No blocker findings (MF003 warnings may still have printed). |
| `1`  | At least one MF001 or MF002 finding, or an MF003 with `--strict`. |
| `2`  | Usage error, e.g. the given path is not a directory. |

## Findings reference

| Code | Severity | Meaning |
|------|----------|---------|
| MF001 | blocker | Two or more migration files declare the same parent -- a fork. |
| MF002 | blocker | A cycle exists in the migration dependency graph. |
| MF003 | warning (blocker under `--strict`) | A migration references a parent not present in the scanned set. |

## JSON output

```bash
migrationfork path/to/migrations --json
```

```json
{
  "path": "path/to/migrations",
  "findings": [
    {
      "code": "MF001",
      "severity": "blocker",
      "message": "2 migrations declare the same parent 'aaa111': this is a fork. ...",
      "files": [
        "path/to/migrations/0002a_add_users.py",
        "path/to/migrations/0002b_add_orders.py"
      ]
    }
  ],
  "blocker_count": 1,
  "warning_count": 0
}
```

Use `blocker_count` / `warning_count` for a quick machine check, or iterate
`findings` for tooling (e.g. posting a PR comment per finding).

## pre-commit

```yaml
# .pre-commit-config.yaml
repos:
  - repo: local
    hooks:
      - id: migrationfork
        name: migrationfork
        entry: migrationfork
        language: system
        args: ["path/to/your/migrations"]
        pass_filenames: false
```

## GitHub Actions

```yaml
- name: Check migration history for forks/cycles
  run: |
    pip install migrationfork
    migrationfork path/to/your/migrations
```

No database service, no `DATABASE_URL`, and no application dependencies are
needed for this step -- it only reads `.py` files as text.

## Interpreting a fork finding

```
[MF001] BLOCKER: 2 migrations declare the same parent 'aaa111': this is a fork.
Alembic will raise 'Multiple heads'; Django will raise 'Conflicting migrations
detected' or resolve non-deterministically.
    - versions/0002a_add_users.py
    - versions/0002b_add_orders.py
```

Both listed files were written independently on top of the same parent
revision/migration (usually because two branches were merged separately).
Fix it the same way you would fix it after `alembic heads` or
`makemigrations --merge` reports it: either renumber one file to depend on
the other (making the history linear again), or create a merge migration
(`alembic merge heads` / `makemigrations --merge`) whose sole job is to join
the two heads.
