"""Auto-detection of a project's CLI entry point and README from a directory.

v0.1 supports two manifest formats:

- Python: ``pyproject.toml``'s ``[project.scripts]`` table. The first entry's
  key is used as the command name, invoked as ``<name> --help``.
- Node.js: ``package.json``'s ``bin`` field, which is either a string (the
  package name is used as the command name) or an object (the first key is
  used). Invoked as ``<name> --help``.

Cargo (``Cargo.toml`` ``[[bin]]``) and Go (``go build`` targets / module
binary names) are NOT supported for auto-detection in v0.1 -- this is a
documented future-work gap (see DETAILS.md). Users targeting those
ecosystems must pass ``--cmd`` explicitly.
"""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from pathlib import Path


@dataclass
class DetectionResult:
    command: str | None
    readme_path: Path | None
    source: str | None
    error: str | None


def _detect_python_command(pyproject_path: Path) -> str | None:
    try:
        text = pyproject_path.read_text(encoding="utf-8")
    except OSError:
        return None

    # Minimal TOML-free parse of [project.scripts] table: avoids adding a
    # tomllib/tomli dependency split across Python versions for one small
    # section. Looks for the table header then the first `name = "..."` line.
    match = re.search(r"^\[project\.scripts\]\s*$", text, re.MULTILINE)
    if not match:
        return None
    rest = text[match.end() :]
    # Stop at the next table header.
    next_table = re.search(r"^\[", rest, re.MULTILINE)
    body = rest[: next_table.start()] if next_table else rest
    entry = re.search(r'^\s*([A-Za-z0-9_.-]+)\s*=', body, re.MULTILINE)
    if entry:
        return entry.group(1)
    return None


def _detect_node_command(package_json_path: Path) -> str | None:
    try:
        data = json.loads(package_json_path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        return None

    bin_field = data.get("bin")
    if isinstance(bin_field, str):
        return data.get("name")
    if isinstance(bin_field, dict) and bin_field:
        return next(iter(bin_field.keys()))
    return None


def detect_project(directory: Path) -> DetectionResult:
    """Detect a README and a `<command> --help` invocation for a project directory."""
    readme_candidates = ["README.md", "readme.md", "Readme.md"]
    readme_path = None
    for name in readme_candidates:
        candidate = directory / name
        if candidate.is_file():
            readme_path = candidate
            break

    if readme_path is None:
        return DetectionResult(
            command=None,
            readme_path=None,
            source=None,
            error=f"no README.md found in {directory}",
        )

    pyproject = directory / "pyproject.toml"
    if pyproject.is_file():
        cmd_name = _detect_python_command(pyproject)
        if cmd_name:
            return DetectionResult(
                command=f"{cmd_name} --help",
                readme_path=readme_path,
                source=f"pyproject.toml [project.scripts] -> {cmd_name}",
                error=None,
            )

    package_json = directory / "package.json"
    if package_json.is_file():
        cmd_name = _detect_node_command(package_json)
        if cmd_name:
            return DetectionResult(
                command=f"{cmd_name} --help",
                readme_path=readme_path,
                source=f"package.json bin -> {cmd_name}",
                error=None,
            )

    return DetectionResult(
        command=None,
        readme_path=readme_path,
        source=None,
        error=(
            f"found README at {readme_path} but could not detect a CLI entry point "
            "from pyproject.toml [project.scripts] or package.json bin; "
            "pass --cmd explicitly (Cargo.toml and go.mod detection are not "
            "supported in v0.1, see DETAILS.md)"
        ),
    )
