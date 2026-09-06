import json
import subprocess
import sys
from pathlib import Path

EXAMPLES = Path(__file__).resolve().parent.parent / "examples"


def run_cli(args: list[str]) -> subprocess.CompletedProcess:
    return subprocess.run(
        [sys.executable, "-m", "readreplicalaggap.cli", *args],
        capture_output=True,
        text=True,
    )


def test_rr001_example_exits_1_and_reports_rr001():
    result = run_cli([str(EXAMPLES / "rr001_django_no_lag_handling.py")])
    assert result.returncode == 1
    assert "RR001" in result.stdout


def test_rr002_example_exits_0_without_strict():
    result = run_cli([str(EXAMPLES / "rr002_low_confidence_match.py")])
    assert result.returncode == 0
    assert "RR002" in result.stdout


def test_rr002_example_exits_1_with_strict():
    result = run_cli(["--strict", str(EXAMPLES / "rr002_low_confidence_match.py")])
    assert result.returncode == 1
    assert "RR002" in result.stdout


def test_clean_examples_exit_0():
    for name in ("clean_wait_for_replica.py", "clean_unrelated_models.py"):
        result = run_cli([str(EXAMPLES / name)])
        assert result.returncode == 0, f"{name}: {result.stdout}"
        assert result.stdout.strip() == ""


def test_json_output_is_valid_and_matches_findings():
    result = run_cli(["--json", str(EXAMPLES / "rr001_django_no_lag_handling.py")])
    assert result.returncode == 1
    data = json.loads(result.stdout)
    assert len(data) == 1
    assert data[0]["code"] == "RR001"
    assert data[0]["severity"] == "blocker"


def test_directory_scan_aggregates_all_examples():
    result = run_cli(["--json", str(EXAMPLES)])
    data = json.loads(result.stdout)
    codes = {f["code"] for f in data}
    assert "RR001" in codes
    assert "RR002" in codes


def test_no_python_files_is_usage_error():
    result = run_cli(["/nonexistent/path/that/has/no/py/files"])
    assert result.returncode == 2


def test_syntax_error_is_usage_error(tmp_path):
    bad = tmp_path / "bad.py"
    bad.write_text("def broken(:\n")
    result = run_cli([str(bad)])
    assert result.returncode == 2
    assert "syntax error" in result.stderr
