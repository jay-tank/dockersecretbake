"""Static AST parsing of Alembic migration files.

Only the ``revision`` and ``down_revision`` module-level assignments are
read. The file is never imported or executed, so migrations with heavy
side effects or unmet third-party imports are still safe to scan.
"""

from __future__ import annotations

import ast

from .models import MigrationNode


def _literal_str(node: ast.expr) -> str | None:
    if isinstance(node, ast.Constant) and isinstance(node.value, str):
        return node.value
    return None


def _extract_parents(node: ast.expr) -> tuple[str, ...]:
    """Extract down_revision value(s): None, a single string, or a tuple/list."""
    if isinstance(node, ast.Constant) and node.value is None:
        return ()
    single = _literal_str(node)
    if single is not None:
        return (single,)
    if isinstance(node, (ast.Tuple, ast.List)):
        values = [_literal_str(elt) for elt in node.elts]
        return tuple(v for v in values if v is not None)
    return ()


def parse_alembic_file(path: str, source: str) -> MigrationNode | None:
    """Parse one file as an Alembic migration.

    Returns None if the file has no top-level ``revision = "..."``
    assignment, meaning it is not an Alembic revision script (e.g.
    ``env.py``, ``script.py.mako``, or an unrelated Python file).
    """
    try:
        tree = ast.parse(source, filename=path)
    except SyntaxError:
        return None

    revision: str | None = None
    down_revision_node: ast.expr | None = None
    saw_down_revision = False

    for stmt in tree.body:
        if not isinstance(stmt, ast.Assign):
            continue
        if len(stmt.targets) != 1 or not isinstance(stmt.targets[0], ast.Name):
            continue
        target_name = stmt.targets[0].id
        if target_name == "revision":
            revision = _literal_str(stmt.value)
        elif target_name == "down_revision":
            down_revision_node = stmt.value
            saw_down_revision = True

    if revision is None:
        return None

    parents: tuple[str, ...] = ()
    if saw_down_revision and down_revision_node is not None:
        parents = _extract_parents(down_revision_node)

    return MigrationNode(node_id=revision, parents=parents, file_path=path, kind="alembic")
