"""AST-based scanner for FX001: currency decimal-place assumption bugs.

FX001 fires only when BOTH of the following appear in the same scope
(module body, or a single function/method body):

1. A "2-decimal-assumption operation":
   - a `* 100` or `/ 100` binary operation, or
   - a format/round call pinned to exactly 2 decimal places (e.g.
     ``round(amount, 2)``, ``f"{amount:.2f}"``, ``"{:.2f}".format(amount)``,
     ``"%.2f" % amount``).
2. A reference to a non-2-decimal ISO 4217 currency code (JPY, KRW, BHD,
   KWD, OMR) as a string literal anywhere in the scope (assignment,
   comparison, dict key/value, f-string, etc.).

Requiring both signals in the same scope is a deliberate false-positive
control: a bare ``* 100`` with no currency-code signal nearby is never
flagged.
"""

from __future__ import annotations

import ast
from pathlib import Path

from .currencies import NON_TWO_DECIMAL
from .models import Finding

_TWO_DP_FORMAT_SUFFIXES = (".2f", ".2F")


class _ScopeCollector(ast.NodeVisitor):
    """Collects, for one function/module scope, its own statements only
    (not nested function bodies), which are then AST-walked separately.
    """


def _iter_scopes(tree: ast.AST):
    """Yield (scope_node, statements) for the module body and every
    function/async function body, where `statements` excludes the bodies
    of any nested functions (so signals in a nested function don't leak
    into the outer scope, and vice versa).
    """

    def body_statements_excluding_nested_functions(body):
        """Return every node reachable from `body` without descending
        into nested FunctionDef/AsyncFunctionDef/Lambda bodies."""
        collected = []

        class _Walker(ast.NodeVisitor):
            def generic_visit(self, node):
                collected.append(node)
                super().generic_visit(node)

            def visit_FunctionDef(self, node):
                collected.append(node)
                # do not descend into nested function body

            def visit_AsyncFunctionDef(self, node):
                collected.append(node)

            def visit_Lambda(self, node):
                collected.append(node)

        walker = _Walker()
        for stmt in body:
            walker.visit(stmt)
        return collected

    yield tree, body_statements_excluding_nested_functions(tree.body)

    for node in ast.walk(tree):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            nodes = body_statements_excluding_nested_functions(node.body)
            # Include the function signature itself (default values,
            # annotations) so e.g. `def f(currency="KRW"):` counts as a
            # currency-code reference in this function's scope.
            nodes.extend(ast.walk(node.args))
            yield node, nodes


def _is_hundred(node: ast.AST) -> bool:
    return isinstance(node, ast.Constant) and node.value == 100


def _find_2dp_operations(nodes: list[ast.AST]) -> list[ast.AST]:
    hits: list[ast.AST] = []
    for node in nodes:
        if isinstance(node, ast.BinOp) and isinstance(node.op, (ast.Mult, ast.Div)):
            if _is_hundred(node.left) or _is_hundred(node.right):
                hits.append(node)
        elif isinstance(node, ast.Call):
            func = node.func
            if isinstance(func, ast.Name) and func.id == "round":
                args = node.args
                if len(args) >= 2 and isinstance(args[1], ast.Constant) and args[1].value == 2:
                    hits.append(node)
            elif isinstance(func, ast.Attribute) and func.attr == "format":
                # "{:.2f}".format(x)
                if isinstance(func.value, ast.Constant) and isinstance(func.value.value, str):
                    if any(suf in func.value.value for suf in _TWO_DP_FORMAT_SUFFIXES):
                        hits.append(node)
        elif isinstance(node, ast.JoinedStr):
            # f"{amount:.2f}"
            for value in node.values:
                if isinstance(value, ast.FormattedValue) and value.format_spec is not None:
                    spec = value.format_spec
                    if isinstance(spec, ast.JoinedStr):
                        for part in spec.values:
                            if isinstance(part, ast.Constant) and isinstance(part.value, str):
                                if any(suf in part.value for suf in _TWO_DP_FORMAT_SUFFIXES):
                                    hits.append(node)
        elif isinstance(node, ast.BinOp) and isinstance(node.op, ast.Mod):
            # "%.2f" % amount
            if isinstance(node.left, ast.Constant) and isinstance(node.left.value, str):
                if any(suf in node.left.value for suf in _TWO_DP_FORMAT_SUFFIXES):
                    hits.append(node)
    return hits


def _find_currency_codes(nodes: list[ast.AST]) -> set[str]:
    found: set[str] = set()
    for node in nodes:
        if isinstance(node, ast.Constant) and isinstance(node.value, str):
            if node.value in NON_TWO_DECIMAL:
                found.add(node.value)
        elif isinstance(node, ast.JoinedStr):
            for value in node.values:
                if isinstance(value, ast.Constant) and isinstance(value.value, str):
                    if value.value in NON_TWO_DECIMAL:
                        found.add(value.value)
    return found


def scan_source(source: str, filename: str = "<string>") -> list[Finding]:
    """Scan Python source code for FX001 findings."""
    try:
        tree = ast.parse(source, filename=filename)
    except SyntaxError:
        return []

    findings: list[Finding] = []
    for _scope_node, nodes in _iter_scopes(tree):
        ops = _find_2dp_operations(nodes)
        if not ops:
            continue
        codes = _find_currency_codes(nodes)
        if not codes:
            continue
        for op in ops:
            currency_list = ", ".join(sorted(codes))
            message = (
                f"FX001: hardcoded 2-decimal-place assumption used alongside "
                f"non-2-decimal currency code(s) {currency_list} in the same "
                f"scope -- this silently corrupts amounts for these currencies."
            )
            findings.append(
                Finding(file=filename, line=op.lineno, code="FX001", message=message)
            )

    findings.sort(key=lambda f: f.line)
    return findings


def scan_path(path: str) -> list[Finding]:
    """Scan a single .py file or recursively scan a directory for .py files."""
    p = Path(path)
    files: list[Path]
    if p.is_dir():
        files = sorted(p.rglob("*.py"))
    else:
        files = [p]

    findings: list[Finding] = []
    for file in files:
        try:
            source = file.read_text(encoding="utf-8")
        except (OSError, UnicodeDecodeError):
            continue
        findings.extend(scan_source(source, filename=str(file)))
    return findings
