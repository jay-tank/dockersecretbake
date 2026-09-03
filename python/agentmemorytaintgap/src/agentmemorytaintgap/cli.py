"""agentmemorytaintgap command-line interface."""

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
        prog="agentmemorytaintgap",
        description=(
            "Flag AI agent memory-write calls that persist untrusted tool/"
            "external/user content into long-term memory with no sanitization "
            "or provenance marker (agent memory poisoning)."
        ),
    )
    parser.add_argument(
        "paths", nargs="+", help="Python files or directories to scan"
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Emit machine-readable JSON instead of human-readable text.",
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="Also fail (exit 1) when only AT002 warnings are present.",
    )
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    files = _iter_python_files(args.paths)
    if not files:
        print("agentmemorytaintgap: no Python files found", file=sys.stderr)
        return 2

    all_findings = []
    had_error = False
    for f in files:
        try:
            findings = scan_file(f)
        except SyntaxError as exc:
            print(f"agentmemorytaintgap: {f}: syntax error: {exc}", file=sys.stderr)
            had_error = True
            continue
        all_findings.extend(findings)

    if had_error:
        return 2

    blockers = [f for f in all_findings if f.rule == "AT001"]
    warnings = [f for f in all_findings if f.rule == "AT002"]

    if args.json:
        payload = {
            "findings": [f.to_dict() for f in all_findings],
            "blockers": len(blockers),
            "warnings": len(warnings),
            "files_scanned": len(files),
        }
        print(json.dumps(payload, indent=2))
    else:
        for finding in all_findings:
            print(str(finding))
        if all_findings:
            print(
                f"\n{len(files)} file(s) scanned · {len(blockers)} blocker(s) · "
                f"{len(warnings)} warning(s)"
            )

    if blockers:
        return 1
    if args.strict and warnings:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
