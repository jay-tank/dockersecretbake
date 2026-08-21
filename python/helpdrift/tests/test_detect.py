from pathlib import Path

from helpdrift.detect import detect_project


def test_detects_python_script_entry_point(tmp_path: Path):
    (tmp_path / "README.md").write_text("# Tool\n")
    (tmp_path / "pyproject.toml").write_text(
        "[project]\nname = \"tool\"\n\n[project.scripts]\ntool = \"tool.cli:main\"\n"
    )
    result = detect_project(tmp_path)
    assert result.command == "tool --help"
    assert result.readme_path == tmp_path / "README.md"
    assert result.error is None


def test_detects_node_bin_string(tmp_path: Path):
    (tmp_path / "README.md").write_text("# Tool\n")
    (tmp_path / "package.json").write_text('{"name": "mytool", "bin": "bin/cli.js"}')
    result = detect_project(tmp_path)
    assert result.command == "mytool --help"


def test_detects_node_bin_object(tmp_path: Path):
    (tmp_path / "README.md").write_text("# Tool\n")
    (tmp_path / "package.json").write_text('{"name": "pkg", "bin": {"othertool": "bin/cli.js"}}')
    result = detect_project(tmp_path)
    assert result.command == "othertool --help"


def test_no_readme_is_an_error(tmp_path: Path):
    result = detect_project(tmp_path)
    assert result.error is not None
    assert result.readme_path is None


def test_readme_but_no_manifest_is_an_error(tmp_path: Path):
    (tmp_path / "README.md").write_text("# Tool\n")
    result = detect_project(tmp_path)
    assert result.command is None
    assert result.readme_path == tmp_path / "README.md"
    assert "explicit" in result.error or "--cmd" in result.error
