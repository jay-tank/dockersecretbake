"""Cross-reference detected log statements against a loaded template store."""

from __future__ import annotations

import re
from dataclasses import dataclass

from .store import TemplateStore
from .templater import WILDCARD, LogStatement

# A statement is reported as LT002 ("close match") rather than LT001 ("no
# match") when its normalized token distance to the nearest stored template
# is small relative to the template's length. This is intentionally a
# simple, documented heuristic -- see DETAILS.md for its exact definition
# and known limitations.
_CLOSE_MATCH_MAX_RATIO = 0.34


def _tokenize(template: str) -> list[str]:
    return template.split()


def _token_edit_distance(a: list[str], b: list[str]) -> int:
    """Classic Levenshtein distance over token sequences (not characters)."""
    if a == b:
        return 0
    m, n = len(a), len(b)
    prev = list(range(n + 1))
    for i in range(1, m + 1):
        curr = [i] + [0] * n
        for j in range(1, n + 1):
            cost = 0 if a[i - 1] == b[j - 1] else 1
            curr[j] = min(
                prev[j] + 1,       # deletion
                curr[j - 1] + 1,   # insertion
                prev[j - 1] + cost,  # substitution
            )
        prev = curr
    return prev[n]


@dataclass
class Finding:
    code: str  # "LT001" or "LT002"
    line: int
    method: str
    template: str
    closest: str | None
    distance: int | None

    def message(self) -> str:
        if self.code == "LT001":
            return (
                f"log statement template {self.template!r} has no match in the "
                "template store (new or drifted log line)"
            )
        return (
            f"log statement template {self.template!r} is a close-but-not-exact "
            f"match to stored template {self.closest!r} "
            f"(token edit distance {self.distance}) -- possible wording drift"
        )

    def __str__(self) -> str:
        return f"line {self.line}: {self.code}: {self.message()}"


def _best_match(template: str, store_templates: list[str]) -> tuple[str | None, int]:
    """Return (closest stored template, token edit distance) or (None, -1) if store is empty."""
    if not store_templates:
        return None, -1
    tokens = _tokenize(template)
    best_template: str | None = None
    best_distance = None
    for stored in store_templates:
        distance = _token_edit_distance(tokens, _tokenize(stored))
        if best_distance is None or distance < best_distance:
            best_distance = distance
            best_template = stored
    return best_template, best_distance if best_distance is not None else -1


def check_statement(statement: LogStatement, store: TemplateStore) -> Finding | None:
    """Return a Finding for `statement` against `store`, or None if it matches cleanly.

    Matching rule for exact match: the statement's derived template, after
    normalization, is identical (case-sensitive, whitespace-collapsed) to a
    template in the store.

    Close-match rule (LT002): not an exact match, but the token-level edit
    distance to the nearest stored template is <= ceil(len(tokens) *
    _CLOSE_MATCH_MAX_RATIO), with a minimum allowance of 1 token so very
    short templates still get a chance to be flagged as "close" rather than
    "no match". A log statement with zero variable interpolation (a fixed
    literal string with no wildcard) is not given special leniency here: a
    literal message either matches a stored template exactly or is treated
    like any other -- see DETAILS.md for the rationale.
    """
    normalized = statement.template
    if normalized in store.templates:
        return None

    closest, distance = _best_match(normalized, store.templates)
    if closest is None:
        return Finding(
            code="LT001",
            line=statement.line,
            method=statement.method,
            template=normalized,
            closest=None,
            distance=None,
        )

    tokens = _tokenize(normalized)
    threshold = max(1, int(len(tokens) * _CLOSE_MATCH_MAX_RATIO + 0.999))
    if distance <= threshold:
        return Finding(
            code="LT002",
            line=statement.line,
            method=statement.method,
            template=normalized,
            closest=closest,
            distance=distance,
        )

    return Finding(
        code="LT001",
        line=statement.line,
        method=statement.method,
        template=normalized,
        closest=None,
        distance=None,
    )


def check_statements(
    statements: list[LogStatement], store: TemplateStore
) -> list[Finding]:
    findings: list[Finding] = []
    for statement in statements:
        finding = check_statement(statement, store)
        if finding is not None:
            findings.append(finding)
    return findings
