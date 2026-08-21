"""Integration tests: invoke the real installed `finetuneleak` CLI as a
subprocess against the real example fixtures, exactly as an end user would.
"""

from __future__ import annotations

import json
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

EXAMPLES_DIR = Path(__file__).parent.parent / "examples"

CLI_AVAILABLE = shutil.which("finetuneleak") is not None


def _run(*args: str) -> subprocess.CompletedProcess:
    if CLI_AVAILABLE:
        cmd = ["finetuneleak", *args]
    else:
        cmd = [sys.executable, "-m", "finetuneleak.cli", *args]
    return subprocess.run(cmd, capture_output=True, text=True)


def test_integration_clean_jsonl_exits_zero():
    result = _run(str(EXAMPLES_DIR / "clean.jsonl"))
    assert result.returncode == 0
    assert result.stdout.strip() == ""


def test_integration_leaky_jsonl_exits_one_with_findings():
    result = _run(str(EXAMPLES_DIR / "leaky.jsonl"))
    assert result.returncode == 1
    assert "FL001" in result.stdout
    assert "FL002" in result.stdout


def test_integration_leaky_jsonl_never_prints_full_secret_values():
    result = _run(str(EXAMPLES_DIR / "leaky.jsonl"))
    combined = result.stdout + result.stderr
    # The exact secret-shaped values planted in the leaky fixture must
    # never appear verbatim in CLI output.
    assert "4111111111111111" not in combined
    assert "sk-abcdefghijklmnopqrstuvwx1234" not in combined
    assert "123-45-6789" not in combined
    assert "jane.doe@example.com" not in combined


def test_integration_json_output_is_parseable_and_redacted():
    result = _run(str(EXAMPLES_DIR / "leaky.jsonl"), "--json")
    assert result.returncode == 1
    data = json.loads(result.stdout)
    assert len(data) >= 3
    codes = {item["code"] for item in data}
    assert "FL001" in codes
    assert "FL002" in codes
    for item in data:
        assert "4111111111111111" not in item["redacted"]
        assert "sk-abcdefghijklmnopqrstuvwx1234" not in item["redacted"]


def test_integration_csv_mode_against_leaky_csv():
    result = _run(
        "--csv", "--text-column", "text", str(EXAMPLES_DIR / "leaky.csv")
    )
    assert result.returncode == 1
    assert "FL001" in result.stdout
    assert "4111111111111111" not in result.stdout


def test_integration_clean_csv_exits_zero():
    result = _run(
        "--csv", "--text-column", "text", str(EXAMPLES_DIR / "clean.csv")
    )
    assert result.returncode == 0


def test_integration_missing_file_exits_two():
    result = _run(str(EXAMPLES_DIR / "does_not_exist.jsonl"))
    assert result.returncode == 2


@pytest.mark.skipif(not CLI_AVAILABLE, reason="finetuneleak not installed on PATH")
def test_integration_cli_entry_point_is_on_path():
    result = subprocess.run(
        ["finetuneleak", "--help"], capture_output=True, text=True
    )
    assert result.returncode == 0
    assert "finetuneleak" in result.stdout
