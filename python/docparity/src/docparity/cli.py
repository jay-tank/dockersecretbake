"""docparity command-line interface."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

from .scanner import scan_file


def _iter_python_files(paths: list[str]) -> list[Path]:
    files: list[Path] = []
    for raw in paths:
        p = Path(raw)
        if p.is_dir():
            files.extend(sorted(p.rglob("*.py")))
        elif p.suffix == ".py":
            files.append(p)
    return files


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="docparity",
        description=(
            "Detect drift between a function's docstring parameters and its "
            "real signature (Google, NumPy, and Sphinx docstring styles)."
        ),
    )
    parser.add_argument(
        "paths", nargs="+", help="Python files or directories to scan"
    )
    parser.add_argument(
        "--stale-only",
        action="store_true",
        help=(
            "Only report stale documented parameters (removed/renamed in "
            "the signature). Suppresses 'missing documentation' findings."
        ),
    )
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    files = _iter_python_files(args.paths)
    if not files:
        print("docparity: no Python files found", file=sys.stderr)
        return 2

    total = 0
    had_error = False
    for f in files:
        try:
            findings = scan_file(f)
        except SyntaxError as exc:
            print(f"docparity: {f}: syntax error: {exc}", file=sys.stderr)
            had_error = True
            continue

        if args.stale_only:
            findings = [fnd for fnd in findings if fnd.kind == "stale"]

        for finding in findings:
            print(str(finding))
            total += 1

    if had_error:
        return 2
    return 1 if total else 0


if __name__ == "__main__":
    raise SystemExit(main())
