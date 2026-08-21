"""helpdrift command-line interface."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from .detect import detect_project
from .diff import compare
from .extractor import extract_usage_block
from .runner import run_help

EXIT_OK = 0
EXIT_DRIFT = 1
EXIT_USAGE_ERROR = 2


def _parse_line_range(value: str) -> tuple[int, int]:
    try:
        start_s, end_s = value.split(":", 1)
        start, end = int(start_s), int(end_s)
    except ValueError as exc:
        raise argparse.ArgumentTypeError(
            f"--line-range must be START:END with integers, got {value!r}"
        ) from exc
    if start < 1 or end < start:
        raise argparse.ArgumentTypeError(f"--line-range {value!r} is not a valid ascending 1-based range")
    return start, end


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="helpdrift",
        description=(
            "Run a CLI tool's --help and diff it against the usage block "
            "documented in its own README.md."
        ),
    )
    sub = parser.add_subparsers(dest="subcommand")

    check = sub.add_parser(
        "check",
        help="Check a target CLI's --help output against its README usage block.",
    )
    check.add_argument(
        "target",
        nargs="?",
        default=".",
        help=(
            "A project directory to auto-detect (looks for README.md and a CLI "
            "entry point in pyproject.toml/package.json), used when --cmd/--readme "
            "are not both given. Defaults to the current directory."
        ),
    )
    check.add_argument(
        "--cmd",
        help='The full command to run, e.g. "mytool --help". Overrides auto-detection.',
    )
    check.add_argument(
        "--readme",
        help="Path to the README.md to check against. Overrides auto-detection.",
    )
    check.add_argument(
        "--block-index",
        type=int,
        default=None,
        help="Use the Nth fenced code block in the README (0-based), skipping the heading heuristic.",
    )
    check.add_argument(
        "--line-range",
        type=_parse_line_range,
        default=None,
        metavar="START:END",
        help="Use this literal 1-based inclusive README line range as the usage text.",
    )
    check.add_argument(
        "--timeout",
        type=float,
        default=15.0,
        help="Seconds to wait for the target command to exit (default: 15).",
    )
    check.add_argument(
        "--json",
        action="store_true",
        dest="as_json",
        help="Emit machine-readable JSON instead of human-readable text.",
    )

    return parser


def _fail_usage(message: str) -> int:
    print(f"helpdrift: error: {message}", file=sys.stderr)
    return EXIT_USAGE_ERROR


def _run_check(args: argparse.Namespace) -> int:
    if args.block_index is not None and args.line_range is not None:
        return _fail_usage("--block-index and --line-range are mutually exclusive")

    command = args.cmd
    readme_path: Path | None = Path(args.readme) if args.readme else None

    if command is None or readme_path is None:
        target_dir = Path(args.target)
        if not target_dir.is_dir():
            return _fail_usage(f"target directory not found: {target_dir}")
        detection = detect_project(target_dir)
        if command is None:
            if detection.error and detection.command is None:
                return _fail_usage(detection.error)
            command = detection.command
        if readme_path is None:
            if detection.readme_path is None:
                return _fail_usage(detection.error or f"no README.md found in {target_dir}")
            readme_path = detection.readme_path

    if not readme_path.is_file():
        return _fail_usage(f"README not found: {readme_path}")

    readme_text = readme_path.read_text(encoding="utf-8")

    extraction = extract_usage_block(
        readme_text,
        block_index=args.block_index,
        line_range=args.line_range,
    )
    if extraction.text is None:
        if args.as_json:
            print(json.dumps({"status": "skipped", "reason": extraction.reason}, indent=2))
        else:
            print(f"helpdrift: skip: {extraction.reason}")
        return EXIT_OK

    run_result = run_help(command, timeout=args.timeout)
    if not run_result.ok:
        return _fail_usage(run_result.error or "failed to run target command")

    diff_result = compare(
        run_result.stdout,
        extraction.text,
        actual_label=f"actual ({command})",
        documented_label=f"documented ({readme_path})",
    )

    if args.as_json:
        payload = {
            "status": "match" if diff_result.matches else "drift",
            "command": command,
            "readme": str(readme_path),
            "heading": extraction.heading,
            "block_start_line": extraction.start_line,
            "block_end_line": extraction.end_line,
            "actual_help_text": run_result.stdout,
            "documented_usage_text": extraction.text,
            "diff": diff_result.unified_diff,
        }
        if not diff_result.matches:
            payload["findings"] = [
                {
                    "code": "HD001",
                    "severity": "blocker",
                    "message": (
                        f"--help output of `{command}` differs from the usage block "
                        f"documented in {readme_path}"
                    ),
                }
            ]
        print(json.dumps(payload, indent=2))
    else:
        if diff_result.matches:
            print(f"helpdrift: OK -- `{command}` --help output matches {readme_path}")
        else:
            print(
                f"HD001 [blocker] `{command}` --help output differs from the usage "
                f"block documented in {readme_path}"
            )
            if extraction.heading:
                print(f"  (matched heading: {extraction.heading!r}, lines {extraction.start_line}-{extraction.end_line})")
            print()
            print(diff_result.unified_diff)

    return EXIT_OK if diff_result.matches else EXIT_DRIFT


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    if args.subcommand is None:
        parser.print_help()
        return EXIT_USAGE_ERROR

    if args.subcommand == "check":
        return _run_check(args)

    return _fail_usage(f"unknown subcommand: {args.subcommand}")


if __name__ == "__main__":
    sys.exit(main())
