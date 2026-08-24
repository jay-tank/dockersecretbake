"""experimenttag command-line interface."""

from __future__ import annotations

import argparse
import json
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
        prog="experimenttag",
        description=(
            "Flag MLflow/Weights & Biases experiment-tracking runs that have "
            "no git-commit-capture mechanism anywhere in scope, so logged "
            "metrics/params can't be traced back to the code that produced "
            "them."
        ),
    )
    parser.add_argument(
        "paths", nargs="+", help="Python files or directories to scan"
    )
    parser.add_argument(
        "--json", action="store_true", help="Emit findings as JSON"
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="Also exit non-zero (1) when only ET002 warnings are found",
    )
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    files = _iter_python_files(args.paths)
    if not files:
        print("experimenttag: no Python files found", file=sys.stderr)
        return 2

    all_findings = []
    had_error = False
    for f in files:
        try:
            findings = scan_file(f)
        except SyntaxError as exc:
            print(f"experimenttag: {f}: syntax error: {exc}", file=sys.stderr)
            had_error = True
            continue
        all_findings.extend(findings)

    if had_error:
        return 2

    if args.json:
        print(json.dumps([f.to_dict() for f in all_findings], indent=2))
    else:
        for finding in all_findings:
            print(str(finding))

    has_blocker = any(f.code == "ET001" for f in all_findings)
    has_warning = any(f.code == "ET002" for f in all_findings)

    if has_blocker:
        return 1
    if args.strict and has_warning:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
