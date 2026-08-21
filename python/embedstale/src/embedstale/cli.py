"""embedstale command-line interface."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from .checker import ES001, ES002, ES003, check_manifest
from .manifest import ManifestError, load_manifest


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="embedstale",
        description=(
            "Detect stale RAG embeddings by comparing a source-document "
            "manifest's recorded content hashes against the current files "
            "on disk. Vector-DB-agnostic: works from a plain manifest file "
            "plus the files on disk, no vector store connection required."
        ),
    )
    parser.add_argument(
        "manifest",
        help="path to the manifest file (JSON or YAML)",
    )
    parser.add_argument(
        "--base-dir",
        default=None,
        help=(
            "directory that manifest paths are resolved against "
            "(default: the manifest file's own directory)"
        ),
    )
    parser.add_argument(
        "--max-age-days",
        type=int,
        default=None,
        metavar="N",
        help=(
            "opt-in: also flag (ES003, warning) entries whose 'embedded_at' "
            "is older than N days, even if the content hash still matches"
        ),
    )
    parser.add_argument(
        "--strict",
        action="store_true",
        help="also exit non-zero (1) when only warnings (ES002/ES003) are present",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        dest="as_json",
        help="emit findings as JSON instead of human-readable text",
    )
    return parser


def _print_text(findings: list, manifest_path: Path) -> None:
    if not findings:
        print(f"embedstale: {manifest_path}: no staleness findings, all clear")
        return

    for finding in findings:
        print(str(finding))

    blockers = sum(1 for f in findings if f.level == "blocker")
    warnings = sum(1 for f in findings if f.level == "warning")
    print(f"embedstale: {blockers} blocker(s), {warnings} warning(s)")


def _print_json(findings: list, manifest_path: str) -> None:
    payload = {
        "manifest": manifest_path,
        "findings": [f.to_dict() for f in findings],
        "summary": {
            "blockers": sum(1 for f in findings if f.level == "blocker"),
            "warnings": sum(1 for f in findings if f.level == "warning"),
        },
    }
    print(json.dumps(payload, indent=2))


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    manifest_path = Path(args.manifest)

    try:
        entries = load_manifest(manifest_path)
    except ManifestError as exc:
        print(f"embedstale: error: {exc}", file=sys.stderr)
        return 2

    base_dir = Path(args.base_dir) if args.base_dir else manifest_path.resolve().parent

    findings = check_manifest(entries, base_dir=base_dir, max_age_days=args.max_age_days)

    if args.as_json:
        _print_json(findings, str(manifest_path))
    else:
        _print_text(findings, manifest_path)

    has_blocker = any(f.code == ES001 for f in findings)
    has_warning = any(f.code in (ES002, ES003) for f in findings)

    if has_blocker:
        return 1
    if args.strict and has_warning:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
