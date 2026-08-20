import json

from embedpin.cli import main


def _write_manifest(tmp_path, records):
    path = tmp_path / "manifest.jsonl"
    with open(path, "w", encoding="utf-8") as fh:
        for r in records:
            fh.write(json.dumps(r) + "\n")
    return str(path)


def test_clean_manifest_exits_zero(tmp_path, capsys):
    manifest = _write_manifest(
        tmp_path,
        [
            {"id": "a", "model_id": "text-embedding-3-small", "dim": 1536},
            {"id": "b", "model_id": "text-embedding-3-small", "dim": 1536},
        ],
    )
    code = main(["check", manifest])
    out = capsys.readouterr().out
    assert code == 0
    assert "no findings" in out


def test_mixed_manifest_exits_one(tmp_path, capsys):
    manifest = _write_manifest(
        tmp_path,
        [
            {"id": "a", "model_id": "text-embedding-3-small", "dim": 1536},
            {"id": "b", "model_id": "text-embedding-ada-002", "dim": 1536},
        ],
    )
    code = main(["check", manifest])
    out = capsys.readouterr().out
    assert code == 1
    assert "EMB002" in out


def test_json_output(tmp_path, capsys):
    manifest = _write_manifest(
        tmp_path,
        [
            {"id": "a", "model_id": "text-embedding-3-small", "dim": 1536},
            {"id": "b", "model_id": "text-embedding-3-small", "dim": 768},
        ],
    )
    code = main(["check", manifest, "--json"])
    out = capsys.readouterr().out
    assert code == 1
    data = json.loads(out)
    assert data[0]["code"] == "EMB001"


def test_query_flags_mismatch(tmp_path, capsys):
    manifest = _write_manifest(
        tmp_path,
        [
            {"id": "a", "model_id": "text-embedding-3-small", "dim": 1536},
            {"id": "b", "model_id": "text-embedding-3-small", "dim": 1536},
        ],
    )
    code = main(
        [
            "check",
            manifest,
            "--query-model-id",
            "text-embedding-ada-002",
            "--query-dim",
            "1536",
        ]
    )
    out = capsys.readouterr().out
    assert code == 1
    assert "EMB003" in out


def test_missing_manifest_file_exits_two(capsys):
    code = main(["check", "/nonexistent/path/manifest.jsonl"])
    err = capsys.readouterr().err
    assert code == 2
    assert "embedpin" in err


def test_malformed_json_line_exits_two(tmp_path, capsys):
    path = tmp_path / "bad.jsonl"
    path.write_text("not json\n")
    code = main(["check", str(path)])
    err = capsys.readouterr().err
    assert code == 2
    assert "invalid JSON" in err


def test_missing_required_field_exits_two(tmp_path, capsys):
    path = tmp_path / "bad.jsonl"
    path.write_text(json.dumps({"id": "a", "dim": 1536}) + "\n")
    code = main(["check", str(path)])
    err = capsys.readouterr().err
    assert code == 2
    assert "missing required field" in err


def test_query_flags_require_both(tmp_path, capsys):
    manifest = _write_manifest(
        tmp_path, [{"id": "a", "model_id": "m", "dim": 10}]
    )
    code = main(["check", manifest, "--query-model-id", "m"])
    err = capsys.readouterr().err
    assert code == 2
    assert "together" in err
