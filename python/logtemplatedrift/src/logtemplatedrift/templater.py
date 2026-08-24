"""Derive an approximate log "template" from a Python logging call's message.

This mirrors, at a much simplified level, the core idea behind Drain3-style
log-template mining: a log message is split into literal text and variable
positions, and the variable positions are replaced with a wildcard so that
messages which only differ in their interpolated values collapse to the same
template.

This module never executes source code. It only works with the AST of the
logging call's message expression.
"""

from __future__ import annotations

import ast
import re
from dataclasses import dataclass

WILDCARD = "<*>"

# Logger receiver names that are treated as "this looks like a logger".
# Kept intentionally narrow (same spirit as this workspace's logredact
# package): a bare heuristic on the *name* of the object the call is made
# on, not a real type check, because static analysis cannot resolve real
# types without executing/importing the module.
_LOGGER_NAME_HINTS = {"log", "logger", "logging"}

_LOG_METHODS = {"debug", "info", "warning", "warn", "error", "critical", "exception", "log"}


@dataclass
class LogStatement:
    """A single detected logging call and its derived template."""

    line: int
    col: int
    method: str
    template: str
    kind: str  # "fstring", "percent", "format", "literal"


def _receiver_looks_like_logger(func: ast.expr) -> str | None:
    """Return the log method name (e.g. "info") if `func` is `<logger>.<method>`."""
    if not isinstance(func, ast.Attribute):
        return None
    if func.attr not in _LOG_METHODS:
        return None

    receiver = func.value
    name = None
    if isinstance(receiver, ast.Name):
        name = receiver.id
    elif isinstance(receiver, ast.Attribute):
        name = receiver.attr

    if name is None:
        return None
    if name.lower() in _LOGGER_NAME_HINTS or "log" in name.lower():
        return func.attr
    return None


def _template_from_joinedstr(node: ast.JoinedStr) -> str:
    """Build a template from an f-string: literal parts kept, {expr} -> wildcard."""
    parts: list[str] = []
    for value in node.values:
        if isinstance(value, ast.Constant) and isinstance(value.value, str):
            parts.append(value.value)
        elif isinstance(value, ast.FormattedValue):
            parts.append(WILDCARD)
        else:  # pragma: no cover - defensive, ast.JoinedStr only has these two
            parts.append(WILDCARD)
    return _normalize("".join(parts))


_PERCENT_PLACEHOLDER_RE = re.compile(r"%(?:\(\w+\))?[-+ #0]*\d*(?:\.\d+)?[a-zA-Z%]")
_FORMAT_PLACEHOLDER_RE = re.compile(r"\{[^{}]*\}")


def _template_from_percent_or_format_literal(text: str, style: str) -> str:
    if style == "percent":
        # A literal "%%" is an escaped percent sign, not a placeholder.
        text = text.replace("%%", "\x00ESCAPED_PERCENT\x00")
        text = _PERCENT_PLACEHOLDER_RE.sub(WILDCARD, text)
        text = text.replace("\x00ESCAPED_PERCENT\x00", "%")
    else:
        text = text.replace("{{", "\x00ESCAPED_BRACE\x00")
        text = _FORMAT_PLACEHOLDER_RE.sub(WILDCARD, text)
        text = text.replace("\x00ESCAPED_BRACE\x00", "{")
    return _normalize(text)


def _normalize(template: str) -> str:
    """Collapse whitespace and repeated adjacent wildcards for stable comparison."""
    template = re.sub(r"\s+", " ", template).strip()
    # Collapse "<*> <*>" runs that can arise from adjacent interpolations
    # (e.g. f"{a}{b}") into a single wildcard, matching Drain3's tendency to
    # treat consecutive variable tokens as one masked span for comparison
    # purposes. This is a simplification documented in DETAILS.md.
    template = re.sub(r"(?:<\*>\s*)+<\*>", WILDCARD, template)
    return template


def extract_log_statements(source: str, filename: str = "<string>") -> list[LogStatement]:
    """Parse `source` and return every detected logging call with its template."""
    tree = ast.parse(source, filename=filename)
    statements: list[LogStatement] = []

    for node in ast.walk(tree):
        if not isinstance(node, ast.Call):
            continue
        method = _receiver_looks_like_logger(node.func)
        if method is None:
            continue
        if not node.args:
            continue

        msg_arg = node.args[0]
        result = _template_from_message_arg(msg_arg)
        if result is None:
            continue
        template, kind = result
        statements.append(
            LogStatement(
                line=node.lineno,
                col=node.col_offset,
                method=method,
                template=template,
                kind=kind,
            )
        )

    statements.sort(key=lambda s: (s.line, s.col))
    return statements


def _template_from_message_arg(msg_arg: ast.expr) -> tuple[str, str] | None:
    """Return (template, kind) for a message argument, or None if unsupported."""
    # f-string: logger.info(f"User {user_id} logged in")
    if isinstance(msg_arg, ast.JoinedStr):
        return _template_from_joinedstr(msg_arg), "fstring"

    # Plain string literal: logger.info("literal message") or
    # logger.info("User %s logged in" % user_id) or
    # logger.info("User {} logged in".format(user_id))
    if isinstance(msg_arg, ast.Constant) and isinstance(msg_arg.value, str):
        text = msg_arg.value
        if _PERCENT_PLACEHOLDER_RE.search(text.replace("%%", "")):
            return _template_from_percent_or_format_literal(text, "percent"), "percent"
        if _FORMAT_PLACEHOLDER_RE.search(text.replace("{{", "").replace("}}", "")):
            return _template_from_percent_or_format_literal(text, "format"), "format"
        return _normalize(text), "literal"

    # "...".format(...) called directly on a string literal, or on a
    # BinOp % (...) for the % style expressed as a binary operator.
    if isinstance(msg_arg, ast.Call) and isinstance(msg_arg.func, ast.Attribute):
        if msg_arg.func.attr == "format" and isinstance(msg_arg.func.value, ast.Constant):
            base = msg_arg.func.value.value
            if isinstance(base, str):
                return _template_from_percent_or_format_literal(base, "format"), "format"

    if isinstance(msg_arg, ast.BinOp) and isinstance(msg_arg.op, ast.Mod):
        if isinstance(msg_arg.left, ast.Constant) and isinstance(msg_arg.left.value, str):
            return _template_from_percent_or_format_literal(msg_arg.left.value, "percent"), "percent"

    return None
