import textwrap

from docparity.cli import main


def _write(tmp_path, name, content):
    p = tmp_path / name
    p.write_text(textwrap.dedent(content))
    return p


def test_cli_exits_zero_when_clean(tmp_path, capsys):
    _write(
        tmp_path,
        "clean.py",
        '''
        def greet(name):
            """Greet.

            Args:
                name: the name
            """
            return name
        ''',
    )
    code = main([str(tmp_path)])
    assert code == 0
    out = capsys.readouterr().out
    assert out == ""


def test_cli_exits_one_and_prints_findings(tmp_path, capsys):
    _write(
        tmp_path,
        "drift.py",
        '''
        def greet(name):
            """Greet.

            Args:
                name: the name
                title: stale
            """
            return name
        ''',
    )
    code = main([str(tmp_path)])
    assert code == 1
    out = capsys.readouterr().out
    assert "title" in out
    assert "drift.py" in out


def test_cli_stale_only_filters_missing_findings(tmp_path, capsys):
    _write(
        tmp_path,
        "drift.py",
        '''
        def greet(name, title):
            """Greet.

            Args:
                name: the name
            """
            return name
        ''',
    )
    code = main([str(tmp_path), "--stale-only"])
    assert code == 0
    out = capsys.readouterr().out
    assert out == ""


def test_cli_no_python_files_found(tmp_path, capsys):
    code = main([str(tmp_path)])
    assert code == 2
    err = capsys.readouterr().err
    assert "no Python files found" in err


def test_cli_syntax_error_reported(tmp_path, capsys):
    _write(tmp_path, "bad.py", "def f(:\n")
    code = main([str(tmp_path)])
    assert code == 2
    err = capsys.readouterr().err
    assert "syntax error" in err
