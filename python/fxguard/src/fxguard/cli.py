import argparse
import sys

from .render import to_json, to_text
from .scanner import scan_path


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="fxguard")
    subparsers = parser.add_subparsers(dest="command", required=True)

    check_parser = subparsers.add_parser(
        "check", help="scan a file or directory for FX001 findings"
    )
    check_parser.add_argument("path", help="file or directory to scan")
    check_parser.add_argument(
        "--json", action="store_true", help="output findings as JSON"
    )

    args = parser.parse_args(argv)

    if args.command == "check":
        findings = scan_path(args.path)
        if args.json:
            print(to_json(findings))
        else:
            print(to_text(findings))
        return 1 if findings else 0

    parser.print_help()
    return 1


if __name__ == "__main__":
    sys.exit(main())
