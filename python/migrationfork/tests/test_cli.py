import json
import os

import pytest

from migrationfork.cli import main

FIXTURES = os.path.join(os.path.dirname(__file__), "..", "examples")


def test_clean_alembic_history_exits_zero(capsys):
    code = main([os.path.join(FIXTURES, "alembic_clean", "versions")])
    assert code == 0
    out = capsys.readouterr().out
    assert "no issues found" in out


def test_alembic_fork_exits_one(capsys):
    code = main([os.path.join(FIXTURES, "alembic_fork", "versions")])
    assert code == 1
    out = capsys.readouterr().out
    assert "MF001" in out


def test_alembic_cycle_exits_one(capsys):
    code = main([os.path.join(FIXTURES, "alembic_cycle", "versions")])
    assert code == 1
    out = capsys.readouterr().out
    assert "MF002" in out


def test_django_fork_exits_one(capsys):
    code = main([os.path.join(FIXTURES, "django_fork")])
    assert code == 1
    out = capsys.readouterr().out
    assert "MF001" in out


def test_django_missing_defaults_to_exit_zero(capsys):
    code = main([os.path.join(FIXTURES, "django_missing")])
    assert code == 0
    out = capsys.readouterr().out
    assert "MF003" in out


def test_django_missing_strict_exits_one():
    code = main([os.path.join(FIXTURES, "django_missing"), "--strict"])
    assert code == 1


def test_json_output_is_valid_json(capsys):
    code = main([os.path.join(FIXTURES, "alembic_fork", "versions"), "--json"])
    assert code == 1
    out = capsys.readouterr().out
    payload = json.loads(out)
    assert payload["blocker_count"] == 1
    assert payload["findings"][0]["code"] == "MF001"


def test_nonexistent_directory_is_usage_error(capsys):
    code = main(["/no/such/directory/at/all"])
    assert code == 2
    err = capsys.readouterr().err
    assert "not a directory" in err


def test_missing_argument_raises_systemexit():
    with pytest.raises(SystemExit):
        main([])
