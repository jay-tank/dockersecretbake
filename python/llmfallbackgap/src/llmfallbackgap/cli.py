"""llmfallbackgap command-line interface."""

from __future__ import annotations

import argparse
import json
import sys
from typing import List

from .scanner import LF001, WARN, Finding, iter_python_files, scan_file


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="llmfallbackgap",
        description=(
            "Detect LLM completion/chat calls with no cross-provider fallback "
            "-- a same-provider retry does not protect against a "
            "provider-wide outage or rate-limit event."
        ),
    )
    parser.add_argument(
        "paths", nargs="+", help="Python files or directories to scan"
    )
    parser.add_argument(
        "--json", action="store_true", help="Emit machine-readable JSON output"
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="Also fail (exit 1) when only LF002 (warning) findings are present",
    )
    return parser


def _print_text(findings: List[Finding]) -> None:
    for finding in findings:
        print(str(finding))
        print(f"  fix: {finding.fix}")


def _print_json(findings: List[Finding]) -> None:
    print(json.dumps([f.to_dict() for f in findings], indent=2))


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    files = iter_python_files(args.paths)
    if not files:
        print("llmfallbackgap: no Python files found", file=sys.stderr)
        return 2

    all_findings: List[Finding] = []
    had_error = False
    for f in files:
        try:
            all_findings.extend(scan_file(f))
        except SyntaxError as exc:
            print(f"llmfallbackgap: {f}: syntax error: {exc}", file=sys.stderr)
            had_error = True

    if had_error:
        return 2

    if args.json:
        _print_json(all_findings)
    else:
        _print_text(all_findings)

    has_blocker = any(f.rule == LF001 for f in all_findings)
    has_warning = any(f.severity == WARN for f in all_findings)

    if has_blocker:
        return 1
    if args.strict and has_warning:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
