"""Parsing of fine-tuning dataset files and finding classification.

Two input shapes are supported:

* JSONL, one JSON object per line, matching the common OpenAI-style
  fine-tuning shape: ``{"messages": [{"role": ..., "content": "..."}]}``.
  We extract every string ``content`` value from every message and scan
  *that extracted text*, not the raw JSON line -- so JSON punctuation,
  field names, and role labels are never treated as scannable data.
* CSV, where a single named text column is scanned per row.

Findings are classified into two codes:

* FL001 (blocker) -- a Luhn-valid credit-card-shaped number or a
  recognizable-prefix API key. High confidence, real secret material.
* FL002 (warning) -- an SSN-shaped digit pattern, an email address, or a
  generic high-entropy token. Lower confidence; on by default as a
  warning, promotable to a failure via --strict.
"""

from __future__ import annotations

import csv
import io
import json
from dataclasses import dataclass

from .detectors import Match, redact, scan_text

FL001 = "FL001"
FL002 = "FL002"

_BLOCKER_KINDS = {"credit_card", "api_key"}


@dataclass(frozen=True)
class Finding:
    code: str  # "FL001" | "FL002"
    kind: str  # "credit_card" | "api_key" | "ssn" | "email" | "high_entropy_token"
    line: int  # 1-based line/row number in the source file
    field: str  # e.g. "messages[1].content" or the CSV column name
    redacted: str  # safe preview, never the full secret

    @property
    def severity(self) -> str:
        return "blocker" if self.code == FL001 else "warning"

    def __str__(self) -> str:
        return f"{self.code} line {self.line} [{self.field}]: {self.redacted}"

    def to_dict(self) -> dict:
        return {
            "code": self.code,
            "kind": self.kind,
            "severity": self.severity,
            "line": self.line,
            "field": self.field,
            "redacted": self.redacted,
        }


class DatasetFormatError(ValueError):
    """Raised when a dataset file cannot be parsed in the expected format."""


def _classify(match: Match) -> str:
    return FL001 if match.kind in _BLOCKER_KINDS else FL002


def _findings_for_text(text: str, line: int, field: str) -> list[Finding]:
    findings = []
    for match in scan_text(text):
        findings.append(
            Finding(
                code=_classify(match),
                kind=match.kind,
                line=line,
                field=field,
                redacted=redact(match.value, match.kind),
            )
        )
    return findings


def scan_jsonl_text(content: str) -> list[Finding]:
    """Scan JSONL content (OpenAI-style fine-tuning shape) for findings."""
    findings: list[Finding] = []
    for lineno, raw_line in enumerate(content.splitlines(), start=1):
        stripped = raw_line.strip()
        if not stripped:
            continue
        try:
            obj = json.loads(stripped)
        except json.JSONDecodeError as exc:
            raise DatasetFormatError(
                f"line {lineno}: invalid JSON ({exc.msg})"
            ) from exc

        if not isinstance(obj, dict) or "messages" not in obj:
            raise DatasetFormatError(
                f"line {lineno}: expected an object with a 'messages' key"
            )

        messages = obj["messages"]
        if not isinstance(messages, list):
            raise DatasetFormatError(f"line {lineno}: 'messages' must be a list")

        for idx, message in enumerate(messages):
            if not isinstance(message, dict):
                continue
            content_value = message.get("content")
            if not isinstance(content_value, str):
                continue
            field = f"messages[{idx}].content"
            findings.extend(_findings_for_text(content_value, lineno, field))
    return findings


def scan_jsonl_file(path: str) -> list[Finding]:
    with open(path, "r", encoding="utf-8") as fh:
        content = fh.read()
    return scan_jsonl_text(content)


def scan_csv_text(content: str, text_column: str) -> list[Finding]:
    """Scan CSV content, extracting values from a single named column."""
    reader = csv.DictReader(io.StringIO(content))
    if reader.fieldnames is None or text_column not in reader.fieldnames:
        raise DatasetFormatError(
            f"column '{text_column}' not found in CSV header "
            f"(available: {reader.fieldnames})"
        )

    findings: list[Finding] = []
    for rowno, row in enumerate(reader, start=2):  # header is row 1
        value = row.get(text_column)
        if not value:
            continue
        findings.extend(_findings_for_text(value, rowno, text_column))
    return findings


def scan_csv_file(path: str, text_column: str) -> list[Finding]:
    with open(path, "r", encoding="utf-8", newline="") as fh:
        content = fh.read()
    return scan_csv_text(content, text_column)
