"""Recursive directory scan that yields MigrationNode objects.

Every ``.py`` file under the target directory is read as text and offered
to both parsers (Alembic first, then Django). Neither parser imports or
executes the file; both are pure ``ast`` inspections. A file recognized by
neither parser is silently skipped (e.g. ``env.py``, ``__init__.py``, or
unrelated Python source living alongside migrations).
"""

from __future__ import annotations

import os

from .alembic_parser import parse_alembic_file
from .django_parser import parse_django_file
from .models import MigrationNode


def scan_directory(root: str) -> list[MigrationNode]:
    nodes: list[MigrationNode] = []
    for dirpath, _dirnames, filenames in os.walk(root):
        for filename in sorted(filenames):
            if not filename.endswith(".py"):
                continue
            path = os.path.join(dirpath, filename)
            try:
                with open(path, encoding="utf-8") as handle:
                    source = handle.read()
            except (OSError, UnicodeDecodeError):
                continue

            node = parse_alembic_file(path, source)
            if node is None:
                node = parse_django_file(path, source)
            if node is not None:
                nodes.append(node)
    return nodes
