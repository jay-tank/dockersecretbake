import hashlib

from embedstale.hashing import compute_sha256


def test_compute_sha256_matches_stdlib(tmp_path):
    p = tmp_path / "doc.md"
    p.write_text("hello world\n")
    expected = "sha256:" + hashlib.sha256(b"hello world\n").hexdigest()
    assert compute_sha256(p) == expected


def test_compute_sha256_changes_with_content(tmp_path):
    p = tmp_path / "doc.md"
    p.write_text("version one")
    first = compute_sha256(p)
    p.write_text("version two")
    second = compute_sha256(p)
    assert first != second


def test_compute_sha256_handles_large_ish_file(tmp_path):
    p = tmp_path / "big.md"
    p.write_text("x" * (1024 * 1024 * 3))  # multiple chunks
    expected = "sha256:" + hashlib.sha256(("x" * (1024 * 1024 * 3)).encode()).hexdigest()
    assert compute_sha256(p) == expected
