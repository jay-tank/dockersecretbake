"""Static AST parsing of Django migration files.

Only the ``dependencies`` module-level list is read from each
``<app>/migrations/NNNN_*.py`` file. The file is never imported or
executed.
"""

from __future__ import annotations

import ast
import os

from .models import MigrationNode


def _literal_str(node: ast.expr) -> str | None:
    if isinstance(node, ast.Constant) and isinstance(node.value, str):
        return node.value
    return None


def _app_label_for(path: str) -> str | None:
    """Given .../<app>/migrations/000x_name.py, return "<app>"."""
    migrations_dir = os.path.dirname(path)
    if os.path.basename(migrations_dir) != "migrations":
        return None
    app_dir = os.path.dirname(migrations_dir)
    app_label = os.path.basename(app_dir)
    if not app_label:
        return None
    return app_label


def parse_django_file(path: str, source: str) -> MigrationNode | None:
    """Parse one file as a Django migration.

    Returns None if the file is not located at ``<app>/migrations/*.py``
    or has no ``Migration`` class recognizable as a migration file.
    """
    app_label = _app_label_for(path)
    if app_label is None:
        return None

    base_name = os.path.basename(path)
    if base_name == "__init__.py" or not base_name.endswith(".py"):
        return None
    migration_name = base_name[: -len(".py")]

    try:
        tree = ast.parse(source, filename=path)
    except SyntaxError:
        return None

    dependencies: list[str] = []
    saw_migration_class = False

    for stmt in tree.body:
        if not isinstance(stmt, ast.ClassDef):
            continue
        if stmt.name != "Migration":
            continue
        saw_migration_class = True
        for body_stmt in stmt.body:
            if not isinstance(body_stmt, ast.Assign):
                continue
            if len(body_stmt.targets) != 1 or not isinstance(body_stmt.targets[0], ast.Name):
                continue
            if body_stmt.targets[0].id != "dependencies":
                continue
            if not isinstance(body_stmt.value, (ast.List, ast.Tuple)):
                continue
            for elt in body_stmt.value.elts:
                if not isinstance(elt, ast.Tuple) or len(elt.elts) != 2:
                    # Skip non-literal entries such as
                    # migrations.swappable_dependency(...) calls.
                    continue
                dep_app = _literal_str(elt.elts[0])
                dep_name = _literal_str(elt.elts[1])
                if dep_app is not None and dep_name is not None:
                    dependencies.append(f"{dep_app}.{dep_name}")

    if not saw_migration_class:
        return None

    node_id = f"{app_label}.{migration_name}"
    return MigrationNode(
        node_id=node_id,
        parents=tuple(dependencies),
        file_path=path,
        kind="django",
    )
