"""Integration test: run helpdrift's CLI against the real example fixture CLI."""

import sys
from pathlib import Path

from helpdrift.cli import EXIT_DRIFT, EXIT_OK, main

EXAMPLES_DIR = Path(__file__).resolve().parent.parent / "examples"


def _cmd() -> str:
    return f'{sys.executable} {EXAMPLES_DIR / "greetctl.py"} --help'


def test_matching_readme_reports_no_drift(capsys):
    code = main(
        [
            "check",
            "--cmd",
            _cmd(),
            "--readme",
            str(EXAMPLES_DIR / "README.md"),
        ]
    )
    out = capsys.readouterr().out
    assert code == EXIT_OK, out
    assert "OK" in out


def test_drifted_readme_is_detected(capsys):
    code = main(
        [
            "check",
            "--cmd",
            _cmd(),
            "--readme",
            str(EXAMPLES_DIR / "README_drifted.md"),
        ]
    )
    out = capsys.readouterr().out
    assert code == EXIT_DRIFT
    assert "HD001" in out
    # the real --help output has --loud and --times; the drifted README has
    # a stale --shout flag and is missing --times entirely.
    assert "--loud" in out
    assert "--shout" in out
    assert "--times" in out
