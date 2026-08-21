import os

from migrationfork.scanner import scan_directory


def test_scan_alembic_fork_fixture():
    fixture = os.path.join(os.path.dirname(__file__), "..", "examples", "alembic_fork", "versions")
    nodes = scan_directory(fixture)
    ids = sorted(n.node_id for n in nodes)
    assert ids == ["aaa111", "bbb222", "ccc333"]
    assert all(n.kind == "alembic" for n in nodes)


def test_scan_django_fork_fixture():
    fixture = os.path.join(os.path.dirname(__file__), "..", "examples", "django_fork")
    nodes = scan_directory(fixture)
    ids = sorted(n.node_id for n in nodes)
    assert ids == ["myapp.0001_initial", "myapp.0002_add_name", "myapp.0002_add_price"]
    assert all(n.kind == "django" for n in nodes)


def test_scan_empty_directory_returns_no_nodes(tmp_path):
    assert scan_directory(str(tmp_path)) == []


def test_scan_skips_unrelated_python_files(tmp_path):
    (tmp_path / "helper.py").write_text("def f():\n    return 1\n")
    assert scan_directory(str(tmp_path)) == []
