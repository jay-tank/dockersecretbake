"""Build a migration dependency graph and detect forks, cycles, and gaps.

Terminology follows the migration files' own vocabulary: a migration's
"parent" is what its ``down_revision`` (Alembic) or ``dependencies``
(Django) field points at.
"""

from __future__ import annotations

from .models import Finding, MigrationNode


def _app_of(node_id: str) -> str:
    """Best-effort "app" grouping used to scope Django fork detection.

    Alembic node ids (bare revision hashes) have no dot, so every Alembic
    node maps to its own single-member group and every parent edge is
    compared globally -- matching Alembic's real linear-history semantics,
    where any two files sharing a down_revision are always a genuine fork.
    """
    if "." in node_id:
        return node_id.rsplit(".", 1)[0]
    return node_id


def analyze(nodes: list[MigrationNode]) -> list[Finding]:
    findings: list[Finding] = []

    by_id: dict[str, MigrationNode] = {}
    for node in nodes:
        by_id[node.node_id] = node

    # All parent edges, used for cycle detection and MF003 (missing parent).
    # fork_edges is scoped: for Django, only edges where the child's app
    # matches the parent's app are compared for MF001, since Django
    # migrations legitimately fan out from a single shared cross-app
    # dependency (that is not a "fork" in the Alembic sense).
    fork_children_by_parent: dict[str, list[MigrationNode]] = {}
    all_parent_refs: set[tuple[str, str]] = set()  # (child_id, parent_id)

    for node in nodes:
        for parent_id in node.parents:
            all_parent_refs.add((node.node_id, parent_id))
            if node.kind == "alembic" or _app_of(node.node_id) == _app_of(parent_id):
                fork_children_by_parent.setdefault(parent_id, []).append(node)

    # MF001: fork -- same parent claimed by 2+ sibling files.
    for parent_id, children in sorted(fork_children_by_parent.items()):
        if len(children) < 2:
            continue
        files = sorted(child.file_path for child in children)
        parent_desc = f"'{parent_id}'" if parent_id in by_id else f"'{parent_id}' (not found in scanned set)"
        findings.append(
            Finding(
                code="MF001",
                severity="blocker",
                message=(
                    f"{len(children)} migrations declare the same parent {parent_desc}: "
                    "this is a fork. Alembic will raise 'Multiple heads'; Django will "
                    "raise 'Conflicting migrations detected' or resolve non-deterministically."
                ),
                files=files,
            )
        )

    # MF002: cycle detection via DFS over the full parent graph.
    WHITE, GRAY, BLACK = 0, 1, 2
    color: dict[str, int] = {node.node_id: WHITE for node in nodes}
    reported_cycle_nodes: set[frozenset[str]] = set()

    def dfs(node_id: str, stack: list[str]) -> None:
        color[node_id] = GRAY
        stack.append(node_id)
        node = by_id.get(node_id)
        if node is not None:
            for parent_id in node.parents:
                if parent_id not in by_id:
                    continue
                parent_color = color.get(parent_id, WHITE)
                if parent_color == WHITE:
                    dfs(parent_id, stack)
                elif parent_color == GRAY:
                    cycle_start = stack.index(parent_id)
                    cycle_nodes = stack[cycle_start:]
                    key = frozenset(cycle_nodes)
                    if key not in reported_cycle_nodes:
                        reported_cycle_nodes.add(key)
                        files = sorted(by_id[n].file_path for n in cycle_nodes if n in by_id)
                        chain = " -> ".join(cycle_nodes + [cycle_nodes[0]])
                        findings.append(
                            Finding(
                                code="MF002",
                                severity="blocker",
                                message=f"Cycle detected in migration graph: {chain}",
                                files=files,
                            )
                        )
        stack.pop()
        color[node_id] = BLACK

    for node in nodes:
        if color[node.node_id] == WHITE:
            dfs(node.node_id, [])

    # MF003: dangling reference -- parent not present anywhere in scan.
    missing_by_parent: dict[str, list[str]] = {}
    for child_id, parent_id in sorted(all_parent_refs):
        if parent_id in by_id:
            continue
        missing_by_parent.setdefault(parent_id, []).append(by_id[child_id].file_path)

    for parent_id, files in sorted(missing_by_parent.items()):
        findings.append(
            Finding(
                code="MF003",
                severity="warning",
                message=(
                    f"Migration(s) reference parent '{parent_id}', which was not found in the "
                    "scanned directory. This is expected for a partial-directory scan or an "
                    "out-of-tree dependency; treat as an error only if the whole history was scanned."
                ),
                files=sorted(files),
            )
        )

    return findings
