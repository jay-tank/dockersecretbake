#!/usr/bin/env python3
"""greetctl - a tiny example CLI used to exercise helpdrift's integration tests."""

import argparse
import sys


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="greetctl", description="Greet someone, loudly or quietly.")
    parser.add_argument("name", nargs="?", default="world", help="who to greet")
    parser.add_argument("--loud", action="store_true", help="shout the greeting in capitals")
    parser.add_argument("--times", type=int, default=1, help="how many times to repeat the greeting")
    return parser


def main(argv=None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    greeting = f"Hello, {args.name}!"
    if args.loud:
        greeting = greeting.upper()
    for _ in range(args.times):
        print(greeting)
    return 0


if __name__ == "__main__":
    sys.exit(main())
