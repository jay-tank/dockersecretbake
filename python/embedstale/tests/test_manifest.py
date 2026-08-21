import json

import pytest

from embedstale.manifest import ManifestError, load_manifest


def test_load_json_manifest(tmp_path):
    manifest = {
        "docs/api.md": {"hash": "sha256:" + "a" * 64, "embedded_at": "2026-01-01T00:00:00Z"},
    }
    p = tmp_path / "manifest.json"
    p.write_text(json.dumps(manifest))

    entries = load_manifest(p)
    assert "docs/api.md" in entries
    entry = entries["docs/api.md"]
    assert entry.hash == "sha256:" + "a" * 64
    assert entry.embedded_at is not None


def test_load_yaml_manifest(tmp_path):
    p = tmp_path / "manifest.yaml"
    p.write_text(
        "docs/api.md:\n"
        f"  hash: sha256:{'b' * 64}\n"
        "  embedded_at: '2026-01-02T00:00:00Z'\n"
    )
    entries = load_manifest(p)
    assert entries["docs/api.md"].hash == f"sha256:{'b' * 64}"


def test_missing_embedded_at_is_optional(tmp_path):
    p = tmp_path / "manifest.json"
    p.write_text(json.dumps({"a.md": {"hash": "sha256:" + "c" * 64}}))
    entries = load_manifest(p)
    assert entries["a.md"].embedded_at is None


def test_manifest_not_found(tmp_path):
    with pytest.raises(ManifestError, match="not found"):
        load_manifest(tmp_path / "nope.json")


def test_manifest_invalid_json(tmp_path):
    p = tmp_path / "manifest.json"
    p.write_text("{not json")
    with pytest.raises(ManifestError, match="invalid JSON"):
        load_manifest(p)


def test_manifest_not_an_object(tmp_path):
    p = tmp_path / "manifest.json"
    p.write_text(json.dumps(["a", "b"]))
    with pytest.raises(ManifestError, match="must be a JSON/YAML object"):
        load_manifest(p)


def test_manifest_entry_missing_hash(tmp_path):
    p = tmp_path / "manifest.json"
    p.write_text(json.dumps({"a.md": {"embedded_at": "2026-01-01T00:00:00Z"}}))
    with pytest.raises(ManifestError, match="missing a string 'hash'"):
        load_manifest(p)


def test_manifest_entry_malformed_hash(tmp_path):
    p = tmp_path / "manifest.json"
    p.write_text(json.dumps({"a.md": {"hash": "md5:deadbeef"}}))
    with pytest.raises(ManifestError, match="malformed 'hash'"):
        load_manifest(p)


def test_manifest_entry_bad_timestamp(tmp_path):
    p = tmp_path / "manifest.json"
    p.write_text(json.dumps({"a.md": {"hash": "sha256:" + "d" * 64, "embedded_at": "not-a-date"}}))
    with pytest.raises(ManifestError, match="invalid 'embedded_at'"):
        load_manifest(p)


def test_empty_manifest_file(tmp_path):
    p = tmp_path / "manifest.json"
    p.write_text("{}")
    assert load_manifest(p) == {}
