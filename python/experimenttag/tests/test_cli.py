import json
import textwrap

from experimenttag.cli import main


def _write(tmp_path, name, content):
    p = tmp_path / name
    p.write_text(textwrap.dedent(content))
    return p


def test_cli_exits_zero_when_clean(tmp_path, capsys):
    _write(
        tmp_path,
        "clean.py",
        """
        import mlflow

        mlflow.autolog()

        with mlflow.start_run():
            mlflow.log_param("lr", 0.01)
        """,
    )
    code = main([str(tmp_path)])
    assert code == 0
    assert capsys.readouterr().out == ""


def test_cli_exits_one_on_et001(tmp_path, capsys):
    _write(
        tmp_path,
        "bad.py",
        """
        import mlflow

        with mlflow.start_run():
            mlflow.log_metric("acc", 0.9)
        """,
    )
    code = main([str(tmp_path)])
    out = capsys.readouterr().out
    assert code == 1
    assert "ET001" in out
    assert "bad.py" in out


def test_cli_et002_alone_exits_zero_without_strict(tmp_path, capsys):
    _write(
        tmp_path,
        "warn.py",
        """
        import subprocess
        import mlflow

        def train():
            commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode()
            print(commit)
            with mlflow.start_run():
                mlflow.log_metric("acc", 0.9)
        """,
    )
    code = main([str(tmp_path)])
    out = capsys.readouterr().out
    assert code == 0
    assert "ET002" in out


def test_cli_et002_fails_with_strict(tmp_path):
    _write(
        tmp_path,
        "warn.py",
        """
        import subprocess
        import mlflow

        def train():
            commit = subprocess.check_output(["git", "rev-parse", "HEAD"]).decode()
            print(commit)
            with mlflow.start_run():
                mlflow.log_metric("acc", 0.9)
        """,
    )
    code = main([str(tmp_path), "--strict"])
    assert code == 1


def test_cli_json_output(tmp_path, capsys):
    _write(
        tmp_path,
        "bad.py",
        """
        import mlflow

        with mlflow.start_run():
            mlflow.log_metric("acc", 0.9)
        """,
    )
    code = main([str(tmp_path), "--json"])
    out = capsys.readouterr().out
    assert code == 1
    data = json.loads(out)
    assert data[0]["code"] == "ET001"


def test_cli_no_python_files_found(tmp_path, capsys):
    code = main([str(tmp_path)])
    err = capsys.readouterr().err
    assert code == 2
    assert "no Python files found" in err


def test_cli_syntax_error_reported(tmp_path, capsys):
    _write(tmp_path, "bad_syntax.py", "def f(:\n")
    code = main([str(tmp_path)])
    err = capsys.readouterr().err
    assert code == 2
    assert "syntax error" in err
