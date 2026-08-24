# experimenttag

Static analyzer that flags MLflow/Weights & Biases experiment-tracking runs
logged with **no git-commit capture anywhere in scope** — the moment the code
changes again, "which commit got us 94% accuracy?" becomes unanswerable.

```bash
pip install experimenttag
experimenttag train.py
```

```
train.py:6: [ET001] (with-block (line 6)) experiment-tracking run has no
git-commit-capture mechanism anywhere in scope; results cannot be traced
back to source code
```

## Why

A training run gets logged with its metrics/params in MLflow or W&B. If
nobody captured which exact version of the code produced that run (a git
commit SHA, at minimum), the run is un-reproducible and un-auditable the
instant the code changes. `experimenttag` parses your Python source (via the
`ast` module — no code execution, no network calls) and flags exactly that
gap.

This is **not** a general reproducibility linter (unseeded RNGs, unpinned
deps, non-deterministic ops — that's a different, broader concern). It is
narrowly scoped to one thing: is the commit that produced this logged run
traceable?

## Important: verify this actually applies to your setup

MLflow and W&B both auto-capture git commit info under some circumstances.
Read [DETAILS.md](DETAILS.md) before treating every ET001 as a real gap —
it documents exactly what each platform captures by default, what disables
it, and where this tool's static analysis can and can't see the difference.

## What it checks

- `mlflow.start_run(...)`, `mlflow.log_param(...)`, `mlflow.log_metric(...)`
- `wandb.init(...)`, `wandb.log(...)`

grouped into "run scopes" (the enclosing function body, or the nearest
`with`-block — see [DETAILS.md](DETAILS.md) for the exact heuristic).

| Code | Severity | Meaning |
| --- | --- | --- |
| `ET001` | blocker | No git-commit-capture mechanism detected anywhere in the run's scope, and (for MLflow) no `mlflow.autolog()` in the file. |
| `ET002` | warning | A git-commit-capture call exists in scope, but it doesn't obviously flow into a call attached to the tracked run (e.g. computed and printed, never logged). |

## Usage

```bash
experimenttag path/to/file_or_dir [...]
experimenttag --json path/to/dir      # machine-readable output
experimenttag --strict path/to/dir    # also fail (exit 1) on ET002 alone
```

Exit codes: `0` clean, `1` ET001 present (or ET002 with `--strict`), `2`
usage error (no files found / syntax error).

See [docs/USAGE.md](docs/USAGE.md) for full CLI docs and CI examples.

## Install from source

```bash
pip install -e ".[dev]"
pytest
```

## License

MIT — see [LICENSE](LICENSE).
