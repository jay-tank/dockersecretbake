"""AST-based scanner for fire-and-forget asyncio.create_task()/ensure_future() calls.

This module never imports or executes the scanned code. It only parses it
with the standard library ``ast`` module and inspects the resulting tree.
"""

from __future__ import annotations

import ast
from dataclasses import dataclass
from pathlib import Path

_TASK_FUNCS = {"create_task", "ensure_future"}

# AST node types that introduce a new lexical scope we do not descend into
# when discovering call sites that belong to an *enclosing* function.
_SCOPE_BOUNDARY = (ast.FunctionDef, ast.AsyncFunctionDef, ast.Lambda, ast.ClassDef)


@dataclass(frozen=True)
class Finding:
    """A single asyncleak finding."""

    code: str
    severity: str  # "blocker" or "warning"
    filename: str
    lineno: int
    col: int
    message: str
    func_name: str

    def __str__(self) -> str:
        return f"{self.filename}:{self.lineno}:{self.col}: {self.code} [{self.severity}] {self.message}"

    def to_dict(self) -> dict:
        return {
            "code": self.code,
            "severity": self.severity,
            "filename": self.filename,
            "line": self.lineno,
            "col": self.col,
            "message": self.message,
            "function": self.func_name,
        }


def _collect_asyncio_aliases(tree: ast.Module) -> tuple[set[str], set[str]]:
    """Return (module_aliases, direct_task_func_names).

    module_aliases: names bound to the ``asyncio`` module itself, e.g. via
    ``import asyncio`` or ``import asyncio as aio``.

    direct_task_func_names: names bound directly to ``create_task`` or
    ``ensure_future`` via ``from asyncio import create_task [as x]``.
    """
    module_aliases: set[str] = set()
    direct_names: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            for alias in node.names:
                if alias.name == "asyncio":
                    module_aliases.add(alias.asname or alias.name)
        elif isinstance(node, ast.ImportFrom):
            if node.module == "asyncio":
                for alias in node.names:
                    if alias.name in _TASK_FUNCS:
                        direct_names.add(alias.asname or alias.name)
    return module_aliases, direct_names


def _is_task_call(node: ast.AST, module_aliases: set[str], direct_names: set[str]) -> bool:
    if not isinstance(node, ast.Call):
        return False
    func = node.func
    if isinstance(func, ast.Attribute) and func.attr in _TASK_FUNCS:
        if isinstance(func.value, ast.Name) and func.value.id in module_aliases:
            return True
        return False
    if isinstance(func, ast.Name) and func.id in direct_names:
        return True
    return False


def _iter_no_nested_scope(node: ast.AST):
    """Yield all descendants of node, without descending into nested scopes.

    ``node`` itself is not yielded. Used to discover call sites that belong
    to a specific enclosing function, without re-discovering call sites that
    belong to a nested function/lambda/class (those are analyzed separately
    as their own scope).
    """
    stack = list(ast.iter_child_nodes(node))
    while stack:
        child = stack.pop()
        yield child
        if isinstance(child, _SCOPE_BOUNDARY):
            continue
        stack.extend(ast.iter_child_nodes(child))


def _build_parent_map(tree: ast.AST) -> dict[int, ast.AST]:
    parents: dict[int, ast.AST] = {}
    for parent in ast.walk(tree):
        for child in ast.iter_child_nodes(parent):
            parents[id(child)] = parent
    return parents


def _names_loaded_in_subtree(node: ast.AST) -> set[str]:
    loaded: set[str] = set()
    for n in ast.walk(node):
        if isinstance(n, ast.Name) and isinstance(n.ctx, ast.Load):
            loaded.add(n.id)
    return loaded


def _classify_call(
    call: ast.Call,
    parents: dict[int, ast.AST],
    func_subtree: ast.AST,
) -> tuple[str, str] | None:
    """Classify a single task-creation call site.

    Returns (code, reason) if it is a finding, or None if it is safe.
    """
    parent = parents.get(id(call))

    # `.add_done_callback(...)` chained directly onto the call.
    if (
        isinstance(parent, ast.Call)
        and isinstance(parent.func, ast.Attribute)
        and parent.func.attr == "add_done_callback"
        and parent.func.value is call
    ):
        return None

    # Bare expression statement: the return value is fully discarded.
    if isinstance(parent, ast.Expr) and parent.value is call:
        return (
            "AL001",
            "return value is discarded (bare expression statement) -- the Task "
            "may be garbage collected before it completes",
        )

    # await asyncio.create_task(...) -- retained for the duration of the await.
    if isinstance(parent, ast.Await):
        return None

    # return / yield asyncio.create_task(...) -- retained by the caller.
    if isinstance(parent, (ast.Return, ast.Yield, ast.YieldFrom)):
        return None

    # Assignment (including chained `a = b = call()` and annotated assignment).
    target_names: list[str] | None = None
    if isinstance(parent, ast.Assign) and parent.value is call:
        target_names = []
        for target in parent.targets:
            if isinstance(target, ast.Name):
                target_names.append(target.id)
            else:
                # Attribute (self.x = ...), Subscript (d[k] = ...), or
                # destructuring target: treat as retained.
                return None
    elif isinstance(parent, ast.AnnAssign) and parent.value is call:
        if isinstance(parent.target, ast.Name):
            target_names = [parent.target.id]
        else:
            return None

    if target_names is not None:
        loaded = _names_loaded_in_subtree(func_subtree)
        if any(name in loaded for name in target_names):
            return None
        return (
            "AL002",
            "assigned to a variable that is never referenced again in this "
            "function body -- the Task may be garbage collected before it "
            "completes",
        )

    # Element of a comprehension (list/set/generator/dict), e.g.
    # `tasks = [asyncio.create_task(x) for x in items]`.
    comp_parent = parent
    if isinstance(
        comp_parent, (ast.ListComp, ast.SetComp, ast.GeneratorExp)
    ) and comp_parent.elt is call:
        return _classify_comprehension(comp_parent, parents, func_subtree)
    if isinstance(comp_parent, ast.DictComp) and (
        comp_parent.key is call or comp_parent.value is call
    ):
        return _classify_comprehension(comp_parent, parents, func_subtree)

    # Anything else (passed as a function/method argument, e.g.
    # `tasks.add(asyncio.create_task(...))`, stored in a data structure
    # literal, used in a boolean/conditional expression, etc.) is treated
    # conservatively as safe -- asyncleak cannot prove the value is
    # discarded. See DETAILS.md for the documented false-negative scope.
    return None


def _classify_comprehension(
    comp: ast.expr,
    parents: dict[int, ast.AST],
    func_subtree: ast.AST,
) -> tuple[str, str] | None:
    parent = parents.get(id(comp))

    if isinstance(parent, ast.Expr) and parent.value is comp:
        return (
            "AL001",
            "comprehension result (containing a task-creation call) is discarded "
            "as a bare expression statement",
        )

    if isinstance(parent, ast.Assign) and parent.value is comp:
        target_names = []
        for target in parent.targets:
            if isinstance(target, ast.Name):
                target_names.append(target.id)
            else:
                return None
        loaded = _names_loaded_in_subtree(func_subtree)
        if any(name in loaded for name in target_names):
            return None
        return (
            "AL002",
            "comprehension result is assigned to a variable that is never "
            "referenced again in this function body -- its Task(s) may be "
            "garbage collected before they complete",
        )

    return None


def _scan_function(
    func_node: ast.AST,
    parents: dict[int, ast.AST],
    module_aliases: set[str],
    direct_names: set[str],
    filename: str,
) -> list[Finding]:
    findings: list[Finding] = []
    func_name = getattr(func_node, "name", "<module>")

    for node in _iter_no_nested_scope(func_node):
        if _is_task_call(node, module_aliases, direct_names):
            result = _classify_call(node, parents, func_node)
            if result is not None:
                code, reason = result
                severity = "blocker" if code == "AL001" else "warning"
                findings.append(
                    Finding(
                        code=code,
                        severity=severity,
                        filename=filename,
                        lineno=node.lineno,
                        col=node.col_offset + 1,
                        message=reason,
                        func_name=func_name,
                    )
                )
    return findings


def scan_source(source: str, filename: str = "<string>") -> list[Finding]:
    """Scan Python source text for fire-and-forget task-creation calls."""
    tree = ast.parse(source, filename=filename)
    parents = _build_parent_map(tree)
    module_aliases, direct_names = _collect_asyncio_aliases(tree)

    findings: list[Finding] = []

    # Module-level top-level statements are their own "scope" too.
    findings.extend(
        _scan_function(tree, parents, module_aliases, direct_names, filename)
    )

    for node in ast.walk(tree):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            findings.extend(
                _scan_function(node, parents, module_aliases, direct_names, filename)
            )

    findings.sort(key=lambda f: (f.lineno, f.col))
    return findings


def scan_file(path: str | Path) -> list[Finding]:
    """Scan a Python file on disk for fire-and-forget task-creation calls."""
    path = Path(path)
    source = path.read_text(encoding="utf-8")
    return scan_source(source, filename=str(path))
