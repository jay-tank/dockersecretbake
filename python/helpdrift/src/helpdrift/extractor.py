"""Extraction of a "usage" fenced code block from a README.md file.

Heuristic (documented in DETAILS.md):

1. Scan the README line by line, tracking Markdown ATX headings (lines
   starting with one or more '#').
2. A heading "matches" if its text (case-insensitive, punctuation ignored)
   contains one of: "usage", "cli", "commands", "getting started".
3. Starting right after a matching heading, look for the first fenced code
   block (``` ... ```, optionally tagged ``text``/``console``/``bash``/``sh``)
   that starts within the next 3 headings OR within the next 500 characters
   of README source, whichever comes first.
4. The first such block found (scanning the file top to bottom) is used.

This is a best-effort heuristic tuned for typical READMEs. When it picks the
wrong block, use one of the explicit overrides:

- ``--block-index N`` - use the Nth fenced code block in the file (0-based),
  ignoring the heading heuristic entirely.
- ``--line-range START:END`` - use the literal (1-based, inclusive) line
  range from the README as the usage text, ignoring fences entirely.
"""

from __future__ import annotations

import re
from dataclasses import dataclass

_HEADING_RE = re.compile(r"^(#{1,6})\s+(.*)$")
_FENCE_RE = re.compile(r"^(```|~~~)(\S*)\s*$")
_MATCH_WORDS = ("usage", "cli", "commands", "getting started")
_MAX_CHARS_AFTER_HEADING = 500
_MAX_HEADINGS_AFTER_HEADING = 3


@dataclass
class ExtractionResult:
    """Result of extracting a usage block from a README."""

    text: str | None
    block_index: int | None
    start_line: int | None
    end_line: int | None
    heading: str | None
    reason: str


def _heading_matches(text: str) -> bool:
    normalized = re.sub(r"[^a-z0-9 ]", " ", text.lower())
    return any(word in normalized for word in _MATCH_WORDS)


def _all_fenced_blocks(lines: list[str]) -> list[tuple[int, int, str]]:
    """Return (start_line, end_line, content) for every fenced block, 1-based inclusive lines."""
    blocks: list[tuple[int, int, str]] = []
    i = 0
    n = len(lines)
    while i < n:
        m = _FENCE_RE.match(lines[i])
        if m:
            fence = m.group(1)
            k = i + 1
            body: list[str] = []
            closed = False
            while k < n:
                if lines[k].strip() == fence:
                    closed = True
                    break
                body.append(lines[k])
                k += 1
            if closed:
                blocks.append((i + 1, k + 1, "\n".join(body)))
                i = k + 1
                continue
        i += 1
    return blocks


def extract_usage_block(
    readme_text: str,
    *,
    block_index: int | None = None,
    line_range: tuple[int, int] | None = None,
) -> ExtractionResult:
    """Extract the documented usage block text from README source.

    ``block_index`` and ``line_range`` are explicit overrides that bypass the
    heading heuristic entirely; at most one of them should be given by callers
    (the CLI enforces mutual exclusivity).
    """
    lines = readme_text.splitlines()

    if line_range is not None:
        start, end = line_range
        if start < 1 or end < start or end > len(lines):
            return ExtractionResult(
                text=None,
                block_index=None,
                start_line=start,
                end_line=end,
                heading=None,
                reason=f"line range {start}:{end} is out of bounds for a {len(lines)}-line README",
            )
        text = "\n".join(lines[start - 1 : end])
        return ExtractionResult(
            text=text,
            block_index=None,
            start_line=start,
            end_line=end,
            heading=None,
            reason="explicit --line-range override",
        )

    all_blocks = _all_fenced_blocks(lines)

    if block_index is not None:
        if block_index < 0 or block_index >= len(all_blocks):
            return ExtractionResult(
                text=None,
                block_index=block_index,
                start_line=None,
                end_line=None,
                heading=None,
                reason=(
                    f"--block-index {block_index} is out of range "
                    f"({len(all_blocks)} fenced block(s) found in README)"
                ),
            )
        start, end, content = all_blocks[block_index]
        return ExtractionResult(
            text=content,
            block_index=block_index,
            start_line=start,
            end_line=end,
            heading=None,
            reason="explicit --block-index override",
        )

    # Heading heuristic: walk headings, and for each matching heading, look
    # for the first fenced block that starts within 3 headings or 500 chars.
    headings: list[tuple[int, str]] = []  # (line_no 1-based, text)
    for idx, line in enumerate(lines):
        m = _HEADING_RE.match(line)
        if m:
            headings.append((idx + 1, m.group(2).strip()))

    for h_pos, (h_line, h_text) in enumerate(headings):
        if not _heading_matches(h_text):
            continue

        # Character offset of the end of this heading line.
        char_offset = sum(len(l) + 1 for l in lines[:h_line])
        # Headings allowed: this heading plus next 3.
        next_headings = headings[h_pos + 1 : h_pos + 1 + _MAX_HEADINGS_AFTER_HEADING]
        heading_limit_line = next_headings[-1][0] if len(next_headings) == _MAX_HEADINGS_AFTER_HEADING else len(lines) + 1

        for start, end, content in all_blocks:
            if start <= h_line:
                continue
            block_char_offset = sum(len(l) + 1 for l in lines[:start])
            within_chars = (block_char_offset - char_offset) <= _MAX_CHARS_AFTER_HEADING
            within_headings = start <= heading_limit_line
            if within_chars or within_headings:
                return ExtractionResult(
                    text=content,
                    block_index=all_blocks.index((start, end, content)),
                    start_line=start,
                    end_line=end,
                    heading=h_text,
                    reason=f"first fenced block after heading {h_text!r} (line {h_line})",
                )

    return ExtractionResult(
        text=None,
        block_index=None,
        start_line=None,
        end_line=None,
        heading=None,
        reason="no matching heading + nearby fenced code block found in README",
    )
