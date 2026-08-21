"""finetuneleak command-line interface."""

from __future__ import annotations

import argparse
import json
import sys

from .scanner import DatasetFormatError, Finding, scan_csv_file, scan_jsonl_file


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="finetuneleak",
        description=(
            "Scan LLM fine-tuning dataset files (JSONL/CSV) for PII- and "
            "secret-looking values before you fine-tune a model on them."
        ),
    )
    parser.add_argument("path", help="Fine-tuning dataset file to scan")
    parser.add_argument(
        "--csv",
        action="store_true",
        help="Treat the input as CSV instead of JSONL",
    )
    parser.add_argument(
        "--text-column",
        default=None,
        help="Name of the text column to scan (required with --csv)",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        dest="as_json",
        help="Emit findings as JSON instead of human-readable text",
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="Also exit non-zero (1) when only FL002 warnings are found",
    )
    return parser


def _print_human(findings: list[Finding]) -> None:
    for finding in findings:
        print(str(finding))


def _print_json(findings: list[Finding]) -> None:
    print(json.dumps([f.to_dict() for f in findings], indent=2))


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    if args.csv and not args.text_column:
        print(
            "finetuneleak: --text-column is required when using --csv",
            file=sys.stderr,
        )
        return 2

    try:
        if args.csv:
            findings = scan_csv_file(args.path, args.text_column)
        else:
            findings = scan_jsonl_file(args.path)
    except FileNotFoundError:
        print(f"finetuneleak: file not found: {args.path}", file=sys.stderr)
        return 2
    except DatasetFormatError as exc:
        print(f"finetuneleak: {args.path}: {exc}", file=sys.stderr)
        return 2

    if args.as_json:
        _print_json(findings)
    else:
        _print_human(findings)

    has_blocker = any(f.severity == "blocker" for f in findings)
    has_warning = any(f.severity == "warning" for f in findings)

    if has_blocker:
        return 1
    if args.strict and has_warning:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
