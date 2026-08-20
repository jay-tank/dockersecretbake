"""Scan Python source for docstring-vs-signature parameter drift."""

from __future__ import annotations

import ast
from dataclasses import dataclass
from pathlib import Path

from .docstring_parser import parse_docstring

# Parameters that are conventionally excluded from docstrings and should
# never trigger an "undocumented parameter" finding.
_IGNORED_PARAMS = {"self", "cls"}


@dataclass
class Finding:
    file: str
    line: int
    function: str
    kind: str  # "stale" (documented but not in signature) or "missing" (in
    # signature but not documented)
    param: str

    def __str__(self) -> str:
        if self.kind == "stale":
            msg = f"docstring documents '{self.param}' which is not a parameter"
        else:
            msg = f"parameter '{self.param}' is not documented"
        return f"{self.file}:{self.line}: {self.function}(): {msg}"


def _real_params(node: ast.FunctionDef | ast.AsyncFunctionDef) -> list[str]:
    args = node.args
    names = []
    for a in args.posonlyargs:
        names.append(a.arg)
    for a in args.args:
        names.append(a.arg)
    if args.vararg:
        names.append(args.vararg.arg)
    for a in args.kwonlyargs:
        names.append(a.arg)
    if args.kwarg:
        names.append(args.kwarg.arg)
    return [n for n in names if n not in _IGNORED_PARAMS]


def _check_function(
    node: ast.FunctionDef | ast.AsyncFunctionDef, filename: str
) -> list[Finding]:
    findings: list[Finding] = []
    doc = ast.get_docstring(node)
    parsed = parse_docstring(doc)
    if not parsed.has_params_section:
        # No documented parameter section -- nothing to compare, and
        # flagging undocumented functions is out of scope (that is a
        # coverage tool's job, not a drift tool's job).
        return findings

    real = _real_params(node)
    real_set = set(real)
    documented = parsed.documented_params
    documented_set = set(documented)

    for name in documented:
        if name not in real_set:
            findings.append(
                Finding(
                    file=filename,
                    line=node.lineno,
                    function=node.name,
                    kind="stale",
                    param=name,
                )
            )

    for name in real:
        if name not in documented_set:
            findings.append(
                Finding(
                    file=filename,
                    line=node.lineno,
                    function=node.name,
                    kind="missing",
                    param=name,
                )
            )

    return findings


def scan_source(source: str, filename: str = "<string>") -> list[Finding]:
    """Scan a source string and return a list of drift findings."""
    tree = ast.parse(source, filename=filename)
    findings: list[Finding] = []
    for node in ast.walk(tree):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            findings.extend(_check_function(node, filename))
    findings.sort(key=lambda f: (f.line, f.function, f.param))
    return findings


def scan_file(path: str | Path) -> list[Finding]:
    """Scan a single Python file on disk and return a list of drift findings."""
    path = Path(path)
    source = path.read_text(encoding="utf-8")
    return scan_source(source, filename=str(path))
