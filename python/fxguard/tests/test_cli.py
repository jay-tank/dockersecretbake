import json
import textwrap

import pytest

from fxguard.cli import main


def _write(tmp_path, name, src):
    f = tmp_path / name
    f.write_text(textwrap.dedent(src).lstrip("\n"))
    return f


def test_check_exits_1_and_prints_finding(tmp_path, capsys):
    f = _write(
        tmp_path,
        "bad.py",
        """
        def f(amount, currency):
            currency = "JPY"
            return amount / 100
        """,
    )
    code = main(["check", str(f)])
    out = capsys.readouterr().out
    assert code == 1
    assert "FX001" in out


def test_check_exits_0_when_clean(tmp_path, capsys):
    f = _write(
        tmp_path,
        "good.py",
        """
        def f(amount, currency):
            currency = "USD"
            return amount / 100
        """,
    )
    code = main(["check", str(f)])
    out = capsys.readouterr().out
    assert code == 0
    assert "no findings" in out


def test_check_json_output(tmp_path, capsys):
    f = _write(
        tmp_path,
        "bad.py",
        """
        def f(amount, currency):
            currency = "KRW"
            return amount * 100
        """,
    )
    code = main(["check", str(f), "--json"])
    out = capsys.readouterr().out
    assert code == 1
    data = json.loads(out)
    assert len(data) == 1
    assert data[0]["code"] == "FX001"


def test_check_requires_path_argument():
    with pytest.raises(SystemExit):
        main(["check"])
