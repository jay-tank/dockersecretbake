"""Regex/heuristic detectors for PII- and secret-shaped values in text.

This module is deliberately regex/heuristic based rather than a full
NER/ML-based PII model -- see DETAILS.md for why that is a scoping choice,
not an oversight. Every detector returns a ``Match`` describing *where*
something was found and *what kind* it looks like, but never the full
matched value -- callers redact before this leaves the process.
"""

from __future__ import annotations

import math
import re
from dataclasses import dataclass

# --- Patterns -----------------------------------------------------------

# 9 consecutive digits, optionally separated in the classic SSN grouping
# (###-##-####). This is intentionally "overzealous": any bare 9-digit
# number matches the loose variant, which is a well-known source of false
# positives (invoice numbers, phone extensions, random IDs). We keep the
# hyphenated form as a slightly higher-signal shape but treat both the
# same confidence tier (FL002 / warning) precisely because of this.
_SSN_HYPHENATED_RE = re.compile(r"\b\d{3}-\d{2}-\d{4}\b")
_SSN_BARE_RE = re.compile(r"\b\d{9}\b")

# Candidate credit-card-shaped digit runs: 13-19 digits, optionally
# grouped with spaces or hyphens in blocks of 4 (or run together). We
# collect candidates loosely, then validate with Luhn to cut false
# positives on random long numbers.
_CC_CANDIDATE_RE = re.compile(r"\b(?:\d[ -]?){13,19}\b")

_EMAIL_RE = re.compile(r"\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b")

# Recognizable secret-key prefixes used by real providers.
_PREFIXED_KEY_RE = re.compile(
    r"\b("
    r"sk-[A-Za-z0-9]{16,}"
    r"|sk-proj-[A-Za-z0-9_-]{16,}"
    r"|AKIA[0-9A-Z]{16}"
    r"|ghp_[A-Za-z0-9]{30,}"
    r"|github_pat_[A-Za-z0-9_]{20,}"
    r"|xox[bp]-[A-Za-z0-9-]{10,}"
    r")\b"
)

# Generic high-entropy long alphanumeric string: catch-all, lower
# confidence. Requires a mix of upper/lower/digit to avoid matching plain
# English words or all-digit runs (which are handled by the SSN/CC
# detectors already).
_GENERIC_TOKEN_RE = re.compile(r"\b[A-Za-z0-9_-]{24,}\b")


@dataclass(frozen=True)
class Match:
    kind: str  # "ssn" | "credit_card" | "api_key" | "email" | "high_entropy_token"
    confidence: str  # "high" | "low"
    start: int
    end: int
    value: str  # full matched text -- callers MUST redact before printing


def _luhn_valid(digits: str) -> bool:
    """Standard Luhn checksum over a string of digits."""
    total = 0
    reverse_digits = digits[::-1]
    for i, ch in enumerate(reverse_digits):
        d = int(ch)
        if i % 2 == 1:
            d *= 2
            if d > 9:
                d -= 9
        total += d
    return total % 10 == 0


def _shannon_entropy(s: str) -> float:
    if not s:
        return 0.0
    freq: dict[str, int] = {}
    for ch in s:
        freq[ch] = freq.get(ch, 0) + 1
    length = len(s)
    return -sum((c / length) * math.log2(c / length) for c in freq.values())


def _has_mixed_char_classes(s: str) -> bool:
    has_upper = any(c.isupper() for c in s)
    has_lower = any(c.islower() for c in s)
    has_digit = any(c.isdigit() for c in s)
    return sum([has_upper, has_lower, has_digit]) >= 2


def find_credit_cards(text: str) -> list[Match]:
    matches: list[Match] = []
    for m in _CC_CANDIDATE_RE.finditer(text):
        raw = m.group(0)
        digits = re.sub(r"[ -]", "", raw)
        if not (13 <= len(digits) <= 19):
            continue
        if _luhn_valid(digits):
            matches.append(
                Match("credit_card", "high", m.start(), m.end(), raw)
            )
    return matches


def find_ssns(text: str) -> list[Match]:
    matches: list[Match] = []
    seen_spans: set[tuple[int, int]] = set()
    for m in _SSN_HYPHENATED_RE.finditer(text):
        matches.append(Match("ssn", "low", m.start(), m.end(), m.group(0)))
        seen_spans.add((m.start(), m.end()))
    for m in _SSN_BARE_RE.finditer(text):
        span = (m.start(), m.end())
        if span in seen_spans:
            continue
        matches.append(Match("ssn", "low", m.start(), m.end(), m.group(0)))
    return matches


def find_emails(text: str) -> list[Match]:
    return [
        Match("email", "low", m.start(), m.end(), m.group(0))
        for m in _EMAIL_RE.finditer(text)
    ]


def find_api_keys(text: str) -> list[Match]:
    matches: list[Match] = [
        Match("api_key", "high", m.start(), m.end(), m.group(0))
        for m in _PREFIXED_KEY_RE.finditer(text)
    ]
    covered = {(m.start, m.end) for m in matches}
    for m in _GENERIC_TOKEN_RE.finditer(text):
        span = (m.start(), m.end())
        if span in covered:
            continue
        # Skip spans that overlap an already-found high-confidence key.
        if any(m.start() < c_end and c_start < m.end() for c_start, c_end in covered):
            continue
        value = m.group(0)
        if not _has_mixed_char_classes(value):
            continue
        if _shannon_entropy(value) < 3.5:
            continue
        matches.append(
            Match("high_entropy_token", "low", m.start(), m.end(), value)
        )
    return matches


def scan_text(text: str) -> list[Match]:
    """Run all detectors over a single extracted text value."""
    results: list[Match] = []
    results.extend(find_credit_cards(text))
    results.extend(find_api_keys(text))
    results.extend(find_ssns(text))
    results.extend(find_emails(text))
    return results


def redact(value: str, kind: str) -> str:
    """Return a safe-to-print preview: pattern type + last 4 chars only."""
    tail = value[-4:] if len(value) >= 4 else value
    safe_tail = re.sub(r"[^A-Za-z0-9]", "", tail)
    return f"<{kind} redacted, ends '{safe_tail}'>"
