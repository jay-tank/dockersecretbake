import json
import sys
import textwrap

from helpdrift.cli import EXIT_DRIFT, EXIT_OK, EXIT_USAGE_ERROR, main


def _write(path, name, content):
    p = path / name
    p.write_text(textwrap.dedent(content))
    return p


def test_cli_match_exits_zero(tmp_path, capsys):
    _write(
        tmp_path,
        "README.md",
        """
        ## Usage

        ```
        hi
        ```
        """,
    )
    code = main(
        [
            "check",
            "--cmd",
            f'{sys.executable} -c "print(\'hi\')"',
            "--readme",
            str(tmp_path / "README.md"),
        ]
    )
    assert code == EXIT_OK
    out = capsys.readouterr().out
    assert "OK" in out


def test_cli_drift_exits_one_with_diff(tmp_path, capsys):
    _write(
        tmp_path,
        "README.md",
        """
        ## Usage

        ```
        expected output
        ```
        """,
    )
    code = main(
        [
            "check",
            "--cmd",
            f'{sys.executable} -c "print(\'actual output\')"',
            "--readme",
            str(tmp_path / "README.md"),
        ]
    )
    assert code == EXIT_DRIFT
    out = capsys.readouterr().out
    assert "HD001" in out
    assert "expected output" in out
    assert "actual output" in out


def test_cli_no_usage_block_is_a_skip_not_a_failure(tmp_path, capsys):
    _write(tmp_path, "README.md", "# Nothing\n\njust prose\n")
    code = main(
        [
            "check",
            "--cmd",
            f'{sys.executable} -c "print(\'x\')"',
            "--readme",
            str(tmp_path / "README.md"),
        ]
    )
    assert code == EXIT_OK
    assert "skip" in capsys.readouterr().out


def test_cli_missing_executable_is_usage_error(tmp_path, capsys):
    _write(tmp_path, "README.md", "## Usage\n\n```\nx\n```\n")
    code = main(
        [
            "check",
            "--cmd",
            "this-does-not-exist-xyz --help",
            "--readme",
            str(tmp_path / "README.md"),
        ]
    )
    assert code == EXIT_USAGE_ERROR
    assert "not found" in capsys.readouterr().err


def test_cli_json_output_on_match(tmp_path, capsys):
    _write(tmp_path, "README.md", "## Usage\n\n```\nhi\n```\n")
    code = main(
        [
            "check",
            "--cmd",
            f'{sys.executable} -c "print(\'hi\')"',
            "--readme",
            str(tmp_path / "README.md"),
            "--json",
        ]
    )
    assert code == EXIT_OK
    payload = json.loads(capsys.readouterr().out)
    assert payload["status"] == "match"


def test_cli_json_output_on_drift_includes_finding(tmp_path, capsys):
    _write(tmp_path, "README.md", "## Usage\n\n```\nexpected\n```\n")
    code = main(
        [
            "check",
            "--cmd",
            f'{sys.executable} -c "print(\'actual\')"',
            "--readme",
            str(tmp_path / "README.md"),
            "--json",
        ]
    )
    assert code == EXIT_DRIFT
    payload = json.loads(capsys.readouterr().out)
    assert payload["status"] == "drift"
    assert payload["findings"][0]["code"] == "HD001"
    assert payload["actual_help_text"].strip() == "actual"
    assert payload["documented_usage_text"].strip() == "expected"


def test_cli_block_index_and_line_range_mutually_exclusive(tmp_path, capsys):
    _write(tmp_path, "README.md", "## Usage\n\n```\nx\n```\n")
    code = main(
        [
            "check",
            "--cmd",
            "true",
            "--readme",
            str(tmp_path / "README.md"),
            "--block-index",
            "0",
            "--line-range",
            "1:2",
        ]
    )
    assert code == EXIT_USAGE_ERROR
    assert "mutually exclusive" in capsys.readouterr().err


def test_cli_readme_not_found(tmp_path, capsys):
    code = main(["check", "--cmd", "true", "--readme", str(tmp_path / "nope.md")])
    assert code == EXIT_USAGE_ERROR
    assert "not found" in capsys.readouterr().err


def test_cli_no_subcommand_prints_help_and_errors(capsys):
    code = main([])
    assert code == EXIT_USAGE_ERROR


def test_cli_auto_detect_from_directory(tmp_path, capsys):
    (tmp_path / "README.md").write_text("## Usage\n\n```\nhi\n```\n")
    (tmp_path / "pyproject.toml").write_text(
        "[project]\nname = \"x\"\n\n[project.scripts]\nechotool = \"x:main\"\n"
    )
    # echotool isn't installed, so this should fail as a usage error (not found),
    # proving auto-detection picked up the right command name.
    code = main(["check", str(tmp_path)])
    assert code == EXIT_USAGE_ERROR
    assert "echotool" in capsys.readouterr().err
