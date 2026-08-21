"""Integration tests that invoke the real, installed `embedstale` console
script as a subprocess against the checked-in example fixtures.

These require the package to be installed (e.g. `pip install -e .`) so that
the `embedstale` entry point is on PATH. They complement the unit tests,
which exercise the library functions directly.
"""

from __future__ import annotations

import json
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

EXAMPLES_DIR = Path(__file__).resolve().parent.parent / "examples"

pytestmark = pytest.mark.skipif(
    shutil.which("embedstale") is None,
    reason="embedstale console script not installed (run `pip install -e .` first)",
)


def _run(*args: str) -> subprocess.CompletedProcess:
    return subprocess.run(
        ["embedstale", *args],
        capture_output=True,
        text=True,
    )


def test_clean_fixture_exits_zero():
    result = _run(str(EXAMPLES_DIR / "clean" / "manifest.json"))
    assert result.returncode == 0, result.stdout + result.stderr
    assert "no staleness findings" in result.stdout


def test_stale_fixture_reports_es001_and_exits_one():
    result = _run(str(EXAMPLES_DIR / "stale" / "manifest.json"))
    assert result.returncode == 1, result.stdout + result.stderr
    assert "ES001" in result.stdout
    assert "docs/api.md" in result.stdout


def test_deleted_fixture_reports_es002_and_exits_zero_without_strict():
    result = _run(str(EXAMPLES_DIR / "deleted" / "manifest.json"))
    assert result.returncode == 0, result.stdout + result.stderr
    assert "ES002" in result.stdout
    assert "docs/old.md" in result.stdout


def test_deleted_fixture_exits_one_with_strict():
    result = _run(str(EXAMPLES_DIR / "deleted" / "manifest.json"), "--strict")
    assert result.returncode == 1, result.stdout + result.stderr


def test_stale_fixture_json_output_is_valid():
    result = _run(str(EXAMPLES_DIR / "stale" / "manifest.json"), "--json")
    assert result.returncode == 1
    payload = json.loads(result.stdout)
    assert payload["summary"]["blockers"] == 1
    assert payload["findings"][0]["code"] == "ES001"


def test_missing_manifest_exits_two():
    result = _run(str(EXAMPLES_DIR / "does-not-exist.json"))
    assert result.returncode == 2
    assert "not found" in result.stderr


def test_help_flag_works():
    result = subprocess.run(
        [sys.executable, "-m", "embedstale.cli", "--help"],
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0
    assert "manifest" in result.stdout
