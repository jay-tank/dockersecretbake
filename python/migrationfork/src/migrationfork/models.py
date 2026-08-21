"""Shared data structures for migrationfork."""

from __future__ import annotations

from dataclasses import dataclass, field


@dataclass(frozen=True)
class MigrationNode:
    """A single migration file, reduced to its identity and parent edges.

    ``node_id`` is the migration's own identity: an Alembic revision hash,
    or ``"<app>.<migration_name>"`` for Django. ``parents`` is the set of
    node ids this migration declares as its dependency/down_revision(s).
    Django and Alembic-merge migrations may declare more than one parent;
    a plain linear Alembic migration has exactly one.
    """

    node_id: str
    parents: tuple[str, ...]
    file_path: str
    kind: str  # "alembic" or "django"


@dataclass
class Finding:
    """A single reported issue."""

    code: str
    severity: str  # "blocker" or "warning"
    message: str
    files: list[str] = field(default_factory=list)

    def to_dict(self) -> dict:
        return {
            "code": self.code,
            "severity": self.severity,
            "message": self.message,
            "files": self.files,
        }
