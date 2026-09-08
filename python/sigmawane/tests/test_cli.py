import json
import subprocess
import sys
from pathlib import Path

EXAMPLES_RULES = Path(__file__).resolve().parent.parent / "examples" / "rules"
EXAMPLES_TARGET = Path(__file__).resolve().parent.parent / "examples" / "target_ransomware.json"


def run_cli(*args):
    return subprocess.run(
        [sys.executable, "-m", "sigmawane.cli", *args],
        capture_output=True,
        text=True,
    )


def test_coverage_profile_exit_code_reflects_gaps():
    result = run_cli("coverage", str(EXAMPLES_RULES), "--profile", "ransomware-core")
    assert result.returncode == 1  # example fixtures don't cover the whole profile
    assert "Missing coverage" in result.stdout


def test_coverage_json_output_is_valid_json():
    result = run_cli(
        "coverage", str(EXAMPLES_RULES), "--target", str(EXAMPLES_TARGET), "--json"
    )
    data = json.loads(result.stdout)
    assert "covered" in data
    assert "missing" in data
    assert "T1059.001" in data["covered"]


def test_coverage_unknown_profile_errors():
    result = run_cli("coverage", str(EXAMPLES_RULES), "--profile", "nope")
    assert result.returncode == 2
    assert "unknown profile" in result.stderr


def test_stale_reports_deprecated_rule():
    result = run_cli("stale", str(EXAMPLES_RULES))
    assert result.returncode == 1
    assert "T1035" in result.stdout
    assert "T1569.002" in result.stdout


def test_stale_json_output():
    result = run_cli("stale", str(EXAMPLES_RULES), "--json")
    data = json.loads(result.stdout)
    assert len(data) == 1
    assert data[0]["deprecated_id"] == "T1035"
