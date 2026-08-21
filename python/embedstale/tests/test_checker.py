from datetime import datetime, timedelta, timezone

from embedstale.checker import ES001, ES002, ES003, check_manifest
from embedstale.hashing import compute_sha256
from embedstale.manifest import ManifestEntry


def _entry(path, hash_, embedded_at=None):
    return ManifestEntry(path=path, hash=hash_, embedded_at=embedded_at)


def test_clean_when_hash_matches(tmp_path):
    doc = tmp_path / "a.md"
    doc.write_text("hello")
    entries = {"a.md": _entry("a.md", compute_sha256(doc))}

    findings = check_manifest(entries, base_dir=tmp_path)
    assert findings == []


def test_es001_on_hash_mismatch(tmp_path):
    doc = tmp_path / "a.md"
    doc.write_text("original content")
    stale_hash = compute_sha256(doc)

    doc.write_text("edited content, no manifest update")
    entries = {"a.md": _entry("a.md", stale_hash)}

    findings = check_manifest(entries, base_dir=tmp_path)
    assert len(findings) == 1
    assert findings[0].code == ES001
    assert findings[0].level == "blocker"
    assert findings[0].path == "a.md"


def test_es002_on_missing_file(tmp_path):
    entries = {"gone.md": _entry("gone.md", "sha256:" + "0" * 64)}
    findings = check_manifest(entries, base_dir=tmp_path)
    assert len(findings) == 1
    assert findings[0].code == ES002
    assert findings[0].level == "warning"


def test_es003_opt_in_max_age(tmp_path):
    doc = tmp_path / "a.md"
    doc.write_text("hello")
    old_time = datetime.now(timezone.utc) - timedelta(days=100)
    entries = {"a.md": _entry("a.md", compute_sha256(doc), embedded_at=old_time)}

    # Off by default.
    assert check_manifest(entries, base_dir=tmp_path) == []

    findings = check_manifest(entries, base_dir=tmp_path, max_age_days=30)
    assert len(findings) == 1
    assert findings[0].code == ES003
    assert findings[0].level == "warning"


def test_es003_not_flagged_when_within_age(tmp_path):
    doc = tmp_path / "a.md"
    doc.write_text("hello")
    recent = datetime.now(timezone.utc) - timedelta(days=1)
    entries = {"a.md": _entry("a.md", compute_sha256(doc), embedded_at=recent)}

    findings = check_manifest(entries, base_dir=tmp_path, max_age_days=30)
    assert findings == []


def test_es001_and_es003_can_both_fire(tmp_path):
    doc = tmp_path / "a.md"
    doc.write_text("original")
    stale_hash = compute_sha256(doc)
    doc.write_text("changed")
    old_time = datetime.now(timezone.utc) - timedelta(days=100)
    entries = {"a.md": _entry("a.md", stale_hash, embedded_at=old_time)}

    findings = check_manifest(entries, base_dir=tmp_path, max_age_days=30)
    codes = {f.code for f in findings}
    assert codes == {ES001, ES003}


def test_multiple_entries_preserve_order(tmp_path):
    a = tmp_path / "a.md"
    a.write_text("a")
    entries = {
        "a.md": _entry("a.md", compute_sha256(a)),
        "missing.md": _entry("missing.md", "sha256:" + "1" * 64),
    }
    findings = check_manifest(entries, base_dir=tmp_path)
    assert len(findings) == 1
    assert findings[0].path == "missing.md"
