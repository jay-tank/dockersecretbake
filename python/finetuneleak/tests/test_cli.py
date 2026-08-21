import json

from finetuneleak.cli import main


def _write(tmp_path, name, content):
    p = tmp_path / name
    p.write_text(content)
    return p


def _jsonl_line(content: str) -> str:
    return json.dumps(
        {
            "messages": [
                {"role": "user", "content": "hi"},
                {"role": "assistant", "content": content},
            ]
        }
    )


def test_cli_clean_file_exits_zero(tmp_path, capsys):
    f = _write(tmp_path, "clean.jsonl", _jsonl_line("nothing sensitive here") + "\n")
    code = main([str(f)])
    assert code == 0
    assert capsys.readouterr().out == ""


def test_cli_blocker_exits_one(tmp_path, capsys):
    f = _write(
        tmp_path, "leak.jsonl", _jsonl_line("card 4111111111111111") + "\n"
    )
    code = main([str(f)])
    out = capsys.readouterr().out
    assert code == 1
    assert "FL001" in out
    assert "4111111111111111" not in out


def test_cli_warning_only_exits_zero_by_default(tmp_path, capsys):
    f = _write(tmp_path, "warn.jsonl", _jsonl_line("email jane@example.com") + "\n")
    code = main([str(f)])
    out = capsys.readouterr().out
    assert code == 0
    assert "FL002" in out


def test_cli_warning_with_strict_exits_one(tmp_path, capsys):
    f = _write(tmp_path, "warn.jsonl", _jsonl_line("email jane@example.com") + "\n")
    code = main([str(f), "--strict"])
    assert code == 1


def test_cli_missing_file_exits_two(tmp_path, capsys):
    code = main([str(tmp_path / "does_not_exist.jsonl")])
    err = capsys.readouterr().err
    assert code == 2
    assert "file not found" in err


def test_cli_bad_jsonl_exits_two(tmp_path, capsys):
    f = _write(tmp_path, "bad.jsonl", "{not valid json\n")
    code = main([str(f)])
    err = capsys.readouterr().err
    assert code == 2
    assert "bad.jsonl" in err


def test_cli_json_output_is_valid_json_and_redacted(tmp_path, capsys):
    f = _write(
        tmp_path, "leak.jsonl", _jsonl_line("card 4111111111111111") + "\n"
    )
    code = main([str(f), "--json"])
    out = capsys.readouterr().out
    assert code == 1
    data = json.loads(out)
    assert len(data) == 1
    assert data[0]["code"] == "FL001"
    assert "4111111111111111" not in out


def test_cli_csv_mode(tmp_path, capsys):
    f = _write(
        tmp_path,
        "data.csv",
        "id,text\n1,clean\n2,contact jane@example.com now\n",
    )
    code = main([str(f), "--csv", "--text-column", "text"])
    out = capsys.readouterr().out
    assert code == 0
    assert "FL002" in out


def test_cli_csv_without_text_column_is_usage_error(tmp_path, capsys):
    f = _write(tmp_path, "data.csv", "id,text\n1,clean\n")
    code = main([str(f), "--csv"])
    err = capsys.readouterr().err
    assert code == 2
    assert "--text-column" in err
