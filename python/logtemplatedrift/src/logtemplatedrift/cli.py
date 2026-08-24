"""logtemplatedrift command-line interface."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from .checker import Finding, check_statements
from .store import TemplateStoreError, load_template_store
from .templater import extract_log_statements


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
        prog="logtemplatedrift",
        description=(
            "Detect drift between source-code log statements and an exported "
            "log-template store (Drain3-style AIOps template stores, or a "
            "plain template list)."
        ),
    )
    parser.add_argument(
        "paths", nargs="+", help="Python files or directories to scan for log statements"
    )
    parser.add_argument(
        "--template-store",
        required=True,
        help="Path to the exported template store (JSON or YAML)",
    )
    parser.add_argument(
        "--json", action="store_true", help="Emit findings as JSON instead of text"
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="Also exit non-zero (1) when only LT002 (close-match) findings are present",
    )
    return parser


def _findings_to_json(findings: list[tuple[str, Finding]]) -> str:
    payload = [
        {
            "file": file,
            "line": f.line,
            "code": f.code,
            "method": f.method,
            "template": f.template,
            "closest": f.closest,
            "distance": f.distance,
            "message": f.message(),
        }
        for file, f in findings
    ]
    return json.dumps(payload, indent=2)


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    try:
        store = load_template_store(args.template_store)
    except (TemplateStoreError, OSError) as exc:
        print(f"logtemplatedrift: {exc}", file=sys.stderr)
        return 2

    files = _iter_python_files(args.paths)
    if not files:
        print("logtemplatedrift: no Python files found", file=sys.stderr)
        return 2

    all_findings: list[tuple[str, Finding]] = []
    had_error = False
    for f in files:
        try:
            source = f.read_text(encoding="utf-8")
            statements = extract_log_statements(source, filename=str(f))
        except SyntaxError as exc:
            print(f"logtemplatedrift: {f}: syntax error: {exc}", file=sys.stderr)
            had_error = True
            continue

        for finding in check_statements(statements, store):
            all_findings.append((str(f), finding))

    all_findings.sort(key=lambda item: (item[0], item[1].line))

    if args.json:
        print(_findings_to_json(all_findings))
    else:
        for file, finding in all_findings:
            print(f"{file}:{finding}")
        if not all_findings and not had_error:
            pass

    if had_error:
        return 2

    has_blocker = any(f.code == "LT001" for _, f in all_findings)
    has_warning = any(f.code == "LT002" for _, f in all_findings)

    if has_blocker:
        return 1
    if args.strict and has_warning:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
