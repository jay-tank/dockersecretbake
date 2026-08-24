import json
import textwrap

from logtemplatedrift.cli import main


def _write(path, name, content):
    p = path / name
    p.write_text(textwrap.dedent(content))
    return p


def _write_store(path, name, templates):
    p = path / name
    p.write_text(json.dumps({"templates": templates}))
    return p


def test_cli_exits_zero_when_clean(tmp_path, capsys):
    _write(
        tmp_path,
        "clean.py",
        '''
        import logging
        logger = logging.getLogger(__name__)

        def handler(user_id, ip):
            logger.info(f"User {user_id} logged in from {ip}")
        ''',
    )
    store = _write_store(tmp_path, "store.json", ["User <*> logged in from <*>"])
    code = main([str(tmp_path), "--template-store", str(store)])
    assert code == 0
    assert capsys.readouterr().out == ""


def test_cli_exits_one_on_lt001(tmp_path, capsys):
    _write(
        tmp_path,
        "drifted.py",
        '''
        def handler(user_id, ip):
            logger.info(f"User {user_id} authenticated via oauth token {ip}")
        ''',
    )
    store = _write_store(tmp_path, "store.json", ["User <*> logged in from <*>"])
    code = main([str(tmp_path), "--template-store", str(store)])
    assert code == 1
    out = capsys.readouterr().out
    assert "LT001" in out
    assert "drifted.py" in out


def test_cli_lt002_alone_is_warning_not_blocker(tmp_path, capsys):
    _write(
        tmp_path,
        "close_drift.py",
        '''
        def handler(user_id, ip):
            logger.info(f"User {user_id} authenticated from {ip}")
        ''',
    )
    store = _write_store(tmp_path, "store.json", ["User <*> logged in from <*>"])
    code = main([str(tmp_path), "--template-store", str(store)])
    assert code == 0
    out = capsys.readouterr().out
    assert "LT002" in out


def test_cli_strict_flag_fails_on_lt002(tmp_path, capsys):
    _write(
        tmp_path,
        "close_drift.py",
        '''
        def handler(user_id, ip):
            logger.info(f"User {user_id} authenticated from {ip}")
        ''',
    )
    store = _write_store(tmp_path, "store.json", ["User <*> logged in from <*>"])
    code = main([str(tmp_path), "--template-store", str(store), "--strict"])
    assert code == 1


def test_cli_json_output(tmp_path, capsys):
    _write(
        tmp_path,
        "drifted.py",
        '''
        def handler(user_id, ip):
            logger.info(f"User {user_id} authenticated via oauth token {ip}")
        ''',
    )
    store = _write_store(tmp_path, "store.json", ["User <*> logged in from <*>"])
    code = main([str(tmp_path), "--template-store", str(store), "--json"])
    assert code == 1
    payload = json.loads(capsys.readouterr().out)
    assert payload[0]["code"] == "LT001"


def test_cli_missing_template_store_is_usage_error(tmp_path, capsys):
    _write(tmp_path, "clean.py", "logger.info('hi')\n")
    code = main([str(tmp_path), "--template-store", str(tmp_path / "nope.json")])
    assert code == 2
    assert "logtemplatedrift:" in capsys.readouterr().err


def test_cli_no_python_files_found(tmp_path, capsys):
    store = _write_store(tmp_path, "store.json", ["x"])
    code = main([str(tmp_path / "missing_dir_but_dir_check"), "--template-store", str(store)])
    assert code == 2


def test_cli_syntax_error_reported(tmp_path, capsys):
    _write(tmp_path, "bad.py", "def f(:\n")
    store = _write_store(tmp_path, "store.json", ["x"])
    code = main([str(tmp_path), "--template-store", str(store)])
    assert code == 2
    assert "syntax error" in capsys.readouterr().err
