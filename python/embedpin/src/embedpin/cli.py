import argparse
import json
import sys

from .models import Query, Record
from .render import to_json, to_text
from .scanner import check_records


def _load_records(path: str) -> list[Record]:
    records: list[Record] = []
    with open(path, "r", encoding="utf-8") as fh:
        for lineno, line in enumerate(fh, start=1):
            line = line.strip()
            if not line:
                continue
            try:
                obj = json.loads(line)
            except json.JSONDecodeError as exc:
                raise ValueError(f"{path}:{lineno}: invalid JSON: {exc}") from exc
            try:
                records.append(
                    Record(
                        id=str(obj["id"]),
                        model_id=str(obj["model_id"]),
                        dim=int(obj["dim"]),
                        model_version=obj.get("model_version"),
                    )
                )
            except KeyError as exc:
                raise ValueError(
                    f"{path}:{lineno}: missing required field {exc}"
                ) from exc
    return records


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="embedpin")
    subparsers = parser.add_subparsers(dest="command", required=True)

    check_parser = subparsers.add_parser(
        "check",
        help="check a JSONL manifest of vector records for model/version/"
        "dimension inconsistencies",
    )
    check_parser.add_argument(
        "manifest",
        help="path to a JSONL file, one record per line: "
        '{"id": ..., "model_id": ..., "dim": ..., "model_version": ...}',
    )
    check_parser.add_argument(
        "--query-model-id", help="model id used to produce a live query embedding"
    )
    check_parser.add_argument(
        "--query-dim", type=int, help="dimensionality of the live query embedding"
    )
    check_parser.add_argument(
        "--query-model-version",
        help="optional version tag for the query embedding's model",
    )
    check_parser.add_argument(
        "--json", action="store_true", help="output findings as JSON"
    )

    args = parser.parse_args(argv)

    if args.command == "check":
        try:
            records = _load_records(args.manifest)
        except (OSError, ValueError) as exc:
            print(f"embedpin: {exc}", file=sys.stderr)
            return 2

        query = None
        if args.query_model_id is not None or args.query_dim is not None:
            if args.query_model_id is None or args.query_dim is None:
                print(
                    "embedpin: --query-model-id and --query-dim must be given "
                    "together",
                    file=sys.stderr,
                )
                return 2
            query = Query(
                model_id=args.query_model_id,
                dim=args.query_dim,
                model_version=args.query_model_version,
            )

        findings = check_records(records, query=query)
        if args.json:
            print(to_json(findings))
        else:
            print(to_text(findings))
        return 1 if findings else 0

    parser.print_help()
    return 1


if __name__ == "__main__":
    sys.exit(main())
