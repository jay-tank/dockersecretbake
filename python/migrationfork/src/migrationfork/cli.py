"""Command-line entry point for migrationfork."""

from __future__ import annotations

import argparse
import json
import sys

from .graph import analyze
from .models import Finding
from .scanner import scan_directory

EXIT_OK = 0
EXIT_BLOCKER = 1
EXIT_USAGE_ERROR = 2


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="migrationfork",
        description=(
            "Static analyzer that detects forked, cyclic, or dangling database "
            "migration histories (Alembic and Django) without a database "
            "connection or a configured migration environment."
        ),
    )
    parser.add_argument(
        "path",
        help="Directory to scan recursively for migration files (e.g. an Alembic "
        "'versions/' directory, or a project root containing '<app>/migrations/' "
        "directories).",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Emit findings as JSON instead of human-readable text.",
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="Treat MF003 (dangling/missing parent reference) warnings as "
        "blockers too, exiting 1 if any are present.",
    )
    return parser


def _print_text(findings: list[Finding], path: str) -> None:
    if not findings:
        print(f"migrationfork: no issues found in {path}")
        return

    for finding in findings:
        label = finding.severity.upper()
        print(f"[{finding.code}] {label}: {finding.message}")
        for file_path in finding.files:
            print(f"    - {file_path}")
        print()

    blockers = [f for f in findings if f.severity == "blocker"]
    warnings = [f for f in findings if f.severity == "warning"]
    print(f"migrationfork: {len(blockers)} blocker(s), {len(warnings)} warning(s)")


def _print_json(findings: list[Finding], path: str) -> None:
    payload = {
        "path": path,
        "findings": [f.to_dict() for f in findings],
        "blocker_count": sum(1 for f in findings if f.severity == "blocker"),
        "warning_count": sum(1 for f in findings if f.severity == "warning"),
    }
    print(json.dumps(payload, indent=2))


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    import os

    if not os.path.isdir(args.path):
        print(f"migrationfork: error: '{args.path}' is not a directory", file=sys.stderr)
        return EXIT_USAGE_ERROR

    nodes = scan_directory(args.path)
    findings = analyze(nodes)

    if args.json:
        _print_json(findings, args.path)
    else:
        _print_text(findings, args.path)

    has_blocker = any(f.severity == "blocker" for f in findings)
    has_warning = any(f.severity == "warning" for f in findings)

    if has_blocker:
        return EXIT_BLOCKER
    if args.strict and has_warning:
        return EXIT_BLOCKER
    return EXIT_OK


if __name__ == "__main__":
    sys.exit(main())
