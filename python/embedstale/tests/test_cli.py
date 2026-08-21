import json

from embedstale.cli import main
from embedstale.hashing import compute_sha256


def _write_manifest(tmp_path, entries):
    p = tmp_path / "manifest.json"
    p.write_text(json.dumps(entries))
    return p


def test_cli_clean_exits_zero(tmp_path, capsys):
    doc = tmp_path / "a.md"
    doc.write_text("hello")
    manifest = _write_manifest(tmp_path, {"a.md": {"hash": compute_sha256(doc)}})

    code = main([str(manifest)])
    assert code == 0
    out = capsys.readouterr().out
    assert "no staleness findings" in out


def test_cli_es001_exits_one(tmp_path, capsys):
    doc = tmp_path / "a.md"
    doc.write_text("original")
    stale_hash = compute_sha256(doc)
    doc.write_text("changed after embedding")
    manifest = _write_manifest(tmp_path, {"a.md": {"hash": stale_hash}})

    code = main([str(manifest)])
    assert code == 1
    out = capsys.readouterr().out
    assert "ES001" in out
    assert "a.md" in out


def test_cli_es002_warning_exits_zero_without_strict(tmp_path, capsys):
    manifest = _write_manifest(tmp_path, {"gone.md": {"hash": "sha256:" + "0" * 64}})
    code = main([str(manifest)])
    assert code == 0
    out = capsys.readouterr().out
    assert "ES002" in out


def test_cli_es002_warning_exits_one_with_strict(tmp_path, capsys):
    manifest = _write_manifest(tmp_path, {"gone.md": {"hash": "sha256:" + "0" * 64}})
    code = main([str(manifest), "--strict"])
    assert code == 1


def test_cli_manifest_not_found_exits_two(tmp_path, capsys):
    code = main([str(tmp_path / "nope.json")])
    assert code == 2
    err = capsys.readouterr().err
    assert "not found" in err


def test_cli_manifest_unparseable_exits_two(tmp_path, capsys):
    p = tmp_path / "manifest.json"
    p.write_text("{bad json")
    code = main([str(p)])
    assert code == 2
    err = capsys.readouterr().err
    assert "invalid JSON" in err


def test_cli_json_output(tmp_path, capsys):
    doc = tmp_path / "a.md"
    doc.write_text("original")
    stale_hash = compute_sha256(doc)
    doc.write_text("changed")
    manifest = _write_manifest(tmp_path, {"a.md": {"hash": stale_hash}})

    code = main([str(manifest), "--json"])
    assert code == 1
    payload = json.loads(capsys.readouterr().out)
    assert payload["summary"]["blockers"] == 1
    assert payload["findings"][0]["code"] == "ES001"


def test_cli_max_age_days(tmp_path, capsys):
    doc = tmp_path / "a.md"
    doc.write_text("hello")
    manifest = _write_manifest(
        tmp_path,
        {"a.md": {"hash": compute_sha256(doc), "embedded_at": "2020-01-01T00:00:00Z"}},
    )
    code = main([str(manifest), "--max-age-days", "30"])
    assert code == 0  # warning only, no --strict
    out = capsys.readouterr().out
    assert "ES003" in out


def test_cli_base_dir_override(tmp_path, capsys):
    src_dir = tmp_path / "sources"
    src_dir.mkdir()
    doc = src_dir / "a.md"
    doc.write_text("hello")

    manifest_dir = tmp_path / "manifests"
    manifest_dir.mkdir()
    manifest = manifest_dir / "manifest.json"
    manifest.write_text(json.dumps({"a.md": {"hash": compute_sha256(doc)}}))

    code = main([str(manifest), "--base-dir", str(src_dir)])
    assert code == 0
