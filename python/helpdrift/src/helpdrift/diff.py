"""Whitespace-normalized comparison and unified-diff rendering.

Normalization rule (documented precisely in DETAILS.md):

1. Split text into lines (universal newlines).
2. For each line: collapse any run of whitespace characters (spaces/tabs)
   into a single space, then strip leading and trailing whitespace.
3. Drop fully-blank lines that result from step 2 only at the very start and
   end of the text (leading/trailing blank lines are ignored); blank lines
   in the middle are preserved as empty strings so that paragraph structure
   in multi-paragraph help text is not collapsed together.
"""

from __future__ import annotations

import difflib
import re
from dataclasses import dataclass

_WS_RE = re.compile(r"[ \t]+")


def normalize(text: str) -> list[str]:
    """Normalize text into a list of comparable lines per the rule above."""
    raw_lines = text.replace("\r\n", "\n").replace("\r", "\n").split("\n")
    normalized = [_WS_RE.sub(" ", line).strip() for line in raw_lines]

    start = 0
    end = len(normalized)
    while start < end and normalized[start] == "":
        start += 1
    while end > start and normalized[end - 1] == "":
        end -= 1
    return normalized[start:end]


@dataclass
class DiffResult:
    """Result of comparing two texts."""

    matches: bool
    normalized_a: list[str]
    normalized_b: list[str]
    unified_diff: str


def unified_diff_text(a_lines: list[str], b_lines: list[str], *, a_label: str, b_label: str) -> str:
    """Render a real unified diff between two normalized line lists."""
    diff = difflib.unified_diff(
        [line + "\n" for line in a_lines],
        [line + "\n" for line in b_lines],
        fromfile=a_label,
        tofile=b_label,
        lineterm="\n",
    )
    return "".join(diff)


def compare(actual_help: str, documented_usage: str, *, actual_label: str, documented_label: str) -> DiffResult:
    """Compare actual --help output against the documented usage block."""
    a = normalize(actual_help)
    b = normalize(documented_usage)
    matches = a == b
    diff_text = "" if matches else unified_diff_text(b, a, a_label=documented_label, b_label=actual_label)
    return DiffResult(matches=matches, normalized_a=a, normalized_b=b, unified_diff=diff_text)
