"""Integration tests: invoke the real `migrationfork` console script as a
subprocess against the example fixtures, exactly as a CI job or
pre-commit hook would.
"""

import json
import os
import shutil
import subprocess
import sys

import pytest

FIXTURES = os.path.join(os.path.dirname(__file__), "..", "examples")

BINARY = shutil.which("migrationfork")


def run(*args):
    cmd = [BINARY] if BINARY else [sys.executable, "-m", "migrationfork.cli"]
    result = subprocess.run(cmd + list(args), capture_output=True, text=True)
    return result


@pytest.mark.skipif(BINARY is None, reason="migrationfork console script not on PATH (run `pip install -e .` first)")
def test_installed_binary_on_clean_fixture():
    result = run(os.path.join(FIXTURES, "alembic_clean", "versions"))
    assert result.returncode == 0
    assert "no issues found" in result.stdout


@pytest.mark.skipif(BINARY is None, reason="migrationfork console script not on PATH (run `pip install -e .` first)")
def test_installed_binary_on_alembic_fork():
    result = run(os.path.join(FIXTURES, "alembic_fork", "versions"), "--json")
    assert result.returncode == 1
    payload = json.loads(result.stdout)
    assert payload["blocker_count"] == 1
    assert payload["findings"][0]["code"] == "MF001"


@pytest.mark.skipif(BINARY is None, reason="migrationfork console script not on PATH (run `pip install -e .` first)")
def test_installed_binary_on_django_fork():
    result = run(os.path.join(FIXTURES, "django_fork"))
    assert result.returncode == 1
    assert "MF001" in result.stdout


@pytest.mark.skipif(BINARY is None, reason="migrationfork console script not on PATH (run `pip install -e .` first)")
def test_installed_binary_on_cycle_fixture():
    result = run(os.path.join(FIXTURES, "alembic_cycle", "versions"))
    assert result.returncode == 1
    assert "MF002" in result.stdout
