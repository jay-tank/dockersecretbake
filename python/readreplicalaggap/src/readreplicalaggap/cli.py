"""readreplicalaggap command-line interface."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from .scanner import Finding, scan_file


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
        prog="readreplicalaggap",
        description=(
            "Detect a write to a primary DB connection immediately followed, "
            "in the same function, by a read of the same data from a read "
            "replica -- the classic replication-lag read-after-write bug."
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
        help="Also exit non-zero (1) when only RR002 (warning) findings are present",
    )
    return parser


def _print_text(findings: list[Finding]) -> None:
    for finding in findings:
        print(str(finding))


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    files = _iter_python_files(args.paths)
    if not files:
        print("readreplicalaggap: no Python files found", file=sys.stderr)
        return 2

    all_findings: list[Finding] = []
    had_error = False
    for f in files:
        try:
            all_findings.extend(scan_file(f))
        except SyntaxError as exc:
            print(f"readreplicalaggap: {f}: syntax error: {exc}", file=sys.stderr)
            had_error = True

    if had_error:
        return 2

    if args.json:
        print(json.dumps([f.to_dict() for f in all_findings], indent=2))
    else:
        _print_text(all_findings)
        blockers = sum(1 for f in all_findings if f.code == "RR001")
        warnings = sum(1 for f in all_findings if f.code == "RR002")
        if all_findings:
            print(
                f"\nreadreplicalaggap: {blockers} blocker(s), {warnings} warning(s) "
                f"in {len(files)} file(s)"
            )

    has_blocker = any(f.code == "RR001" for f in all_findings)
    has_warning = any(f.code == "RR002" for f in all_findings)

    if has_blocker:
        return 1
    if args.strict and has_warning:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
