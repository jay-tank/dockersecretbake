"""Loading and validating embedstale manifests.

A manifest records, per source document, the content hash that was embedded
into a vector store at ingestion time. embedstale does not create this file
itself -- it is expected to be written by your own RAG ingestion pipeline as
a bookkeeping artifact each time a document is (re-)embedded.

Supported formats: JSON (``.json``) and YAML (``.yaml`` / ``.yml``).

Schema (top level object, keys are POSIX-style relative paths):

    {
      "docs/api.md": {
        "hash": "sha256:8f4e...",
        "embedded_at": "2026-01-01T00:00:00Z"
      },
      "docs/faq.md": {
        "hash": "sha256:3b1a...",
        "embedded_at": "2026-01-03T12:30:00Z"
      }
    }

- ``hash`` is required and must be of the form ``sha256:<64 hex chars>``.
- ``embedded_at`` is optional. When present it must be an ISO-8601
  timestamp; it is only used for the opt-in ``--max-age-days`` check.
"""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path
from typing import Any

_HASH_RE = re.compile(r"^sha256:[0-9a-f]{64}$")


class ManifestError(ValueError):
    """Raised when a manifest file cannot be found or parsed."""


@dataclass(frozen=True)
class ManifestEntry:
    """A single manifest record for one source document."""

    path: str
    hash: str
    embedded_at: datetime | None


def _parse_embedded_at(raw: Any, path: str) -> datetime | None:
    if raw is None:
        return None
    if not isinstance(raw, str):
        raise ManifestError(
            f"manifest entry {path!r}: 'embedded_at' must be a string, got {type(raw).__name__}"
        )
    text = raw.strip()
    # datetime.fromisoformat doesn't accept a trailing 'Z' before Python 3.11.
    if text.endswith("Z"):
        text = text[:-1] + "+00:00"
    try:
        return datetime.fromisoformat(text)
    except ValueError as exc:
        raise ManifestError(
            f"manifest entry {path!r}: invalid 'embedded_at' timestamp {raw!r}: {exc}"
        ) from exc


def _parse_entries(data: Any, source: Path) -> dict[str, ManifestEntry]:
    if not isinstance(data, dict):
        raise ManifestError(
            f"{source}: manifest must be a JSON/YAML object mapping paths to entries, "
            f"got {type(data).__name__}"
        )

    entries: dict[str, ManifestEntry] = {}
    for path, record in data.items():
        if not isinstance(path, str):
            raise ManifestError(f"{source}: manifest keys must be strings, got {path!r}")
        if not isinstance(record, dict):
            raise ManifestError(
                f"{source}: manifest entry {path!r} must be an object, got {type(record).__name__}"
            )

        raw_hash = record.get("hash")
        if not isinstance(raw_hash, str):
            raise ManifestError(
                f"{source}: manifest entry {path!r} is missing a string 'hash' field"
            )
        if not _HASH_RE.match(raw_hash):
            raise ManifestError(
                f"{source}: manifest entry {path!r} has malformed 'hash' {raw_hash!r}; "
                "expected 'sha256:<64 hex chars>'"
            )

        embedded_at = _parse_embedded_at(record.get("embedded_at"), path)
        entries[path] = ManifestEntry(path=path, hash=raw_hash, embedded_at=embedded_at)

    return entries


def load_manifest(manifest_path: Path) -> dict[str, ManifestEntry]:
    """Load and validate a manifest file (JSON or YAML).

    Raises:
        ManifestError: if the file does not exist, cannot be parsed, or does
            not conform to the manifest schema.
    """
    if not manifest_path.is_file():
        raise ManifestError(f"manifest file not found: {manifest_path}")

    text = manifest_path.read_text(encoding="utf-8")
    suffix = manifest_path.suffix.lower()

    if suffix in (".yaml", ".yml"):
        import yaml

        try:
            data = yaml.safe_load(text)
        except yaml.YAMLError as exc:
            raise ManifestError(f"{manifest_path}: invalid YAML: {exc}") from exc
    else:
        try:
            data = json.loads(text)
        except json.JSONDecodeError as exc:
            raise ManifestError(f"{manifest_path}: invalid JSON: {exc}") from exc

    if data is None:
        data = {}

    return _parse_entries(data, manifest_path)
