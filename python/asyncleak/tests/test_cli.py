import json
import subprocess
import sys
from pathlib import Path

EXAMPLES = Path(__file__).resolve().parent.parent / "examples"


def run_cli(args: list[str]) -> subprocess.CompletedProcess:
    return subprocess.run(
        [sys.executable, "-m", "asyncleak.cli", *args],
        capture_output=True,
        text=True,
    )


def test_bare_discard_exits_1_and_reports_al001():
    result = run_cli([str(EXAMPLES / "bare_discard.py")])
    assert result.returncode == 1
    assert "AL001" in result.stdout


def test_near_miss_exits_0_without_strict():
    result = run_cli([str(EXAMPLES / "near_miss_unused_var.py")])
    assert result.returncode == 0
    assert "AL002" in result.stdout


def test_near_miss_exits_1_with_strict():
    result = run_cli(["--strict", str(EXAMPLES / "near_miss_unused_var.py")])
    assert result.returncode == 1
    assert "AL002" in result.stdout


def test_clean_examples_exit_0():
    for name in (
        "clean_stored_and_used.py",
        "clean_done_callback.py",
        "clean_instance_attribute_set.py",
    ):
        result = run_cli([str(EXAMPLES / name)])
        assert result.returncode == 0, f"{name}: {result.stdout}"
        assert result.stdout.strip() == ""


def test_json_output_is_valid_and_matches_findings():
    result = run_cli(["--json", str(EXAMPLES / "bare_discard.py")])
    assert result.returncode == 1
    data = json.loads(result.stdout)
    assert len(data) == 1
    assert data[0]["code"] == "AL001"
    assert data[0]["severity"] == "blocker"


def test_directory_scan_aggregates_all_examples():
    result = run_cli(["--json", str(EXAMPLES)])
    data = json.loads(result.stdout)
    codes = {f["code"] for f in data}
    assert "AL001" in codes
    assert "AL002" in codes


def test_no_python_files_is_usage_error():
    result = run_cli(["/nonexistent/path/that/has/no/py/files"])
    assert result.returncode == 2


def test_syntax_error_is_usage_error(tmp_path):
    bad = tmp_path / "bad.py"
    bad.write_text("def broken(:\n")
    result = run_cli([str(bad)])
    assert result.returncode == 2
    assert "syntax error" in result.stderr
