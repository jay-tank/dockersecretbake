# Examples

Fixtures used by the integration tests (`tests/test_integration_cli.py`), demonstrating
each finding code against both MLflow and W&B:

| File | Expected result |
| --- | --- |
| `mlflow_no_git_capture.py` | ET001 (blocker) |
| `mlflow_autolog_clean.py` | clean (`mlflow.autolog()` present) |
| `mlflow_manual_git_attached_clean.py` | clean (git commit explicitly logged) |
| `mlflow_git_computed_not_logged.py` | ET002 (warning) |
| `wandb_no_git_capture.py` | ET001 (blocker; `disable_git=True`) |
| `wandb_manual_git_attached_clean.py` | clean (git commit attached to `wandb.config`) |
