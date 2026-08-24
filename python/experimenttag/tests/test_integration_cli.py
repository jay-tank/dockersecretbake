"""Integration tests: run the real installed `experimenttag` CLI against the
example fixtures in examples/, as a subprocess (not calling main() directly).
"""

import subprocess
import sys
from pathlib import Path

EXAMPLES = Path(__file__).resolve().parent.parent / "examples"


def _run(*args):
    return subprocess.run(
        [sys.executable, "-m", "experimenttag.cli", *args],
        capture_output=True,
        text=True,
    )


def test_mlflow_no_git_capture_is_blocker():
    result = _run(str(EXAMPLES / "mlflow_no_git_capture.py"))
    assert result.returncode == 1
    assert "ET001" in result.stdout


def test_mlflow_autolog_clean():
    result = _run(str(EXAMPLES / "mlflow_autolog_clean.py"))
    assert result.returncode == 0
    assert result.stdout == ""


def test_mlflow_manual_git_attached_clean():
    result = _run(str(EXAMPLES / "mlflow_manual_git_attached_clean.py"))
    assert result.returncode == 0
    assert result.stdout == ""


def test_mlflow_git_computed_not_logged_is_warning():
    result = _run(str(EXAMPLES / "mlflow_git_computed_not_logged.py"))
    assert result.returncode == 0
    assert "ET002" in result.stdout


def test_mlflow_git_computed_not_logged_strict_fails():
    result = _run(str(EXAMPLES / "mlflow_git_computed_not_logged.py"), "--strict")
    assert result.returncode == 1


def test_wandb_no_git_capture_is_blocker():
    result = _run(str(EXAMPLES / "wandb_no_git_capture.py"))
    assert result.returncode == 1
    assert "ET001" in result.stdout


def test_wandb_manual_git_attached_clean():
    result = _run(str(EXAMPLES / "wandb_manual_git_attached_clean.py"))
    assert result.returncode == 0
    assert result.stdout == ""


def test_scan_whole_examples_dir_json():
    result = _run(str(EXAMPLES), "--json")
    assert result.returncode == 1
    assert "ET001" in result.stdout
    assert "ET002" in result.stdout
