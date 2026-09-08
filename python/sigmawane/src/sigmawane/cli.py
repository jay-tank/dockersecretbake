"""Command-line interface for sigmawane."""

from __future__ import annotations

import argparse
import json
import sys

from .core import PROFILES, coverage_gap, load_rules, stale_techniques


def _load_target_ids(args) -> list[str]:
    if args.profile:
        if args.profile not in PROFILES:
            names = ", ".join(sorted(PROFILES))
            print(f"error: unknown profile '{args.profile}'. Available: {names}", file=sys.stderr)
            sys.exit(2)
        return PROFILES[args.profile]
    if args.target:
        with open(args.target, encoding="utf-8") as fh:
            data = json.load(fh)
        if isinstance(data, dict):
            data = data.get("techniques", [])
        if not isinstance(data, list):
            print("error: --target file must be a JSON list of technique IDs "
                  "(or an object with a 'techniques' list)", file=sys.stderr)
            sys.exit(2)
        return data
    print("error: one of --profile or --target is required", file=sys.stderr)
    sys.exit(2)


def cmd_coverage(args) -> int:
    rules = load_rules(args.rules_dir)
    targets = _load_target_ids(args)
    result = coverage_gap(rules, targets)

    if args.json:
        print(json.dumps(result, indent=2))
    else:
        print(f"Rules scanned: {len(rules)}")
        print(f"Target techniques: {result['total_targets']}")
        print(f"Covered: {len(result['covered'])}")
        print(f"Missing: {len(result['missing'])}")
        if result["missing"]:
            print("\nMissing coverage for:")
            for tid in result["missing"]:
                print(f"  {tid}")
    return 1 if result["missing"] else 0


def cmd_stale(args) -> int:
    rules = load_rules(args.rules_dir)
    findings = stale_techniques(rules)

    if args.json:
        print(json.dumps(findings, indent=2))
    else:
        if not findings:
            print("No deprecated ATT&CK technique references found.")
        else:
            print(f"Found {len(findings)} rule(s) referencing deprecated technique IDs:\n")
            for f in findings:
                title = f["title"] or f["path"]
                print(f"  {title}")
                print(f"    file: {f['path']}")
                print(f"    {f['deprecated_id']} is deprecated -> use {f['replacement_id']}")
    return 1 if findings else 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="sigmawane",
        description="Coverage-gap and staleness analysis for Sigma detection rules "
        "against MITRE ATT&CK.",
    )
    sub = parser.add_subparsers(dest="command", required=True)

    p_cov = sub.add_parser("coverage", help="Report ATT&CK techniques with no detection coverage")
    p_cov.add_argument("rules_dir", help="Directory of Sigma rule YAML files")
    group = p_cov.add_mutually_exclusive_group(required=True)
    group.add_argument("--profile", help=f"Named target profile ({', '.join(sorted(PROFILES))})")
    group.add_argument("--target", help="Path to a JSON file listing target technique IDs")
    p_cov.add_argument("--json", action="store_true", help="Output JSON")
    p_cov.set_defaults(func=cmd_coverage)

    p_stale = sub.add_parser("stale", help="Report rules tagged with deprecated ATT&CK technique IDs")
    p_stale.add_argument("rules_dir", help="Directory of Sigma rule YAML files")
    p_stale.add_argument("--json", action="store_true", help="Output JSON")
    p_stale.set_defaults(func=cmd_stale)

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
