# Usage

## Install

```bash
pip install experimenttag
```

## CLI

```
experimenttag path [path ...] [--json] [--strict]
```

- `paths` — one or more Python files or directories (directories are scanned
  recursively for `*.py`).
- `--json` — emit findings as a JSON array instead of human-readable lines.
- `--strict` — also exit `1` when only `ET002` warnings were found (by
  default, only `ET001` blockers cause a non-zero exit).

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No `ET001` findings (and no `ET002` findings if `--strict`). |
| `1` | At least one `ET001` finding (or `ET002` with `--strict`). |
| `2` | Usage error: no Python files found, or a file failed to parse. |

## Examples

Scan a single file:

```bash
experimenttag train.py
```

Scan a whole project, machine-readable:

```bash
experimenttag --json src/ | jq '.[] | select(.code == "ET001")'
```

Fail CI on both blockers and warnings:

```bash
experimenttag --strict src/
```

## Sample output

```
$ experimenttag examples/mlflow_no_git_capture.py
examples/mlflow_no_git_capture.py:6: [ET001] (with-block (line 6)) experiment-tracking run has no git-commit-capture mechanism anywhere in scope; results cannot be traced back to source code

$ echo $?
1
```

```
$ experimenttag --json examples/mlflow_no_git_capture.py
[
  {
    "code": "ET001",
    "severity": "blocker",
    "file": "examples/mlflow_no_git_capture.py",
    "line": 6,
    "scope": "with-block (line 6)",
    "platform": "mlflow",
    "message": "experiment-tracking run has no git-commit-capture mechanism anywhere in scope; results cannot be traced back to source code"
  }
]
```

## CI integration (GitHub Actions)

```yaml
- name: Check experiment-run git traceability
  run: |
    pip install experimenttag
    experimenttag --strict src/
```

## Fixing a finding

Attach the commit hash directly to the run, e.g.:

```python
import subprocess
import mlflow

commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode().strip()
with mlflow.start_run():
    mlflow.log_param("git_commit", commit)
    mlflow.log_metric("accuracy", 0.94)
```

or, for MLflow, enable autologging (which captures git info as part of its
default run-context tagging):

```python
import mlflow
mlflow.autolog()
```

For W&B, either leave git capture at its default (do not pass
`disable_git=True` / set `WANDB_DISABLE_CODE`), or attach a manually
captured commit to `wandb.config`:

```python
import subprocess
import wandb

commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode().strip()
wandb.init(project="demo")
wandb.config.update({"git_commit": commit})
```

See [../DETAILS.md](../DETAILS.md) for the exact scope-grouping heuristic
and the verified MLflow/W&B default-behavior findings.
