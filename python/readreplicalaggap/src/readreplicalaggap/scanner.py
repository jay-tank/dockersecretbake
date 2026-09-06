"""AST-based scanner for write-then-immediate-replica-read replication-lag bugs.

This module never imports or executes the scanned code. It only parses it
with the standard library ``ast`` module and inspects the resulting tree.

See DETAILS.md for the exact, disclosed detection heuristic (same-function
scope, proximity window, and naming-convention-based primary/replica and
same-target matching) and its documented false-positive/false-negative
surface.
"""

from __future__ import annotations

import ast
from dataclasses import dataclass
from pathlib import Path

# ---------------------------------------------------------------------------
# Vocabulary tables (documented in DETAILS.md)
# ---------------------------------------------------------------------------

# Method names on a Django-style default manager / queryset / model instance
# that represent a WRITE.
_DJANGO_WRITE_METHODS = {"save", "create", "update", "delete", "get_or_create",
                          "update_or_create", "bulk_create", "bulk_update"}

# Method names on a Django-style manager / queryset that represent a READ.
_DJANGO_READ_METHODS = {"get", "filter", "all", "first", "last", "exists",
                         "count", "values", "values_list", "get_object_or_404",
                         "aggregate", "earliest", "latest"}

# `.using(<alias>)` aliases that mean "primary".
_PRIMARY_ALIASES = {"default", "primary", "master", "write"}

# `.using(<alias>)` aliases that mean "replica".
_REPLICA_ALIASES = {"replica", "read_replica", "replica1", "replica2",
                     "reader", "read", "slave", "follower"}

# SQLAlchemy-style write method names.
_SQLA_WRITE_METHODS = {"add", "add_all", "commit", "delete", "flush"}

# SQLAlchemy/raw-connection style read method names.
_SQLA_READ_METHODS = {"query", "execute", "get", "scalar", "scalars", "all",
                       "first", "one", "one_or_none"}

# Substrings in a variable/attribute base name that mark it as the PRIMARY
# connection/session when no Django `.using(...)` qualifier is present.
_PRIMARY_NAME_HINTS = ("primary", "write", "master", "leader")

# Substrings in a variable/attribute base name that mark it as the REPLICA
# connection/session.
_REPLICA_NAME_HINTS = ("replica", "read", "reader", "slave", "follower")

# Function-name substrings that indicate deliberate lag-handling was
# performed between the write and the read.
_LAG_HANDLING_NAME_HINTS = (
    "wait_for_replica", "wait_for_replication", "check_replication_lag",
    "ensure_replica", "ensure_caught_up", "replica_caught_up",
    "wait_replica", "poll_replica", "replication_lag", "lag_check",
    "check_lag",
)

# How many further statements after a write we still consider "immediately
# following" for the purpose of pairing it with a later read. This is a
# blunt proximity heuristic, not a real reachability/dataflow analysis --
# see DETAILS.md.
_PROXIMITY_WINDOW = 5


@dataclass(frozen=True)
class Finding:
    """A single readreplicalaggap finding."""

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


# ---------------------------------------------------------------------------
# Small AST helpers
# ---------------------------------------------------------------------------

def _base_name(node: ast.AST) -> str | None:
    """Return the root identifier of a dotted attribute/name chain.

    e.g. `primary_db.execute(...)`'s func.value -> "primary_db";
    `self.replica_session.query(...)`'s func.value -> None (base is `self`,
    not useful) unless the attribute itself carries the hint, handled by
    caller via attr name too.
    """
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Attribute):
        return node.attr
    return None


def _name_has_hint(name: str | None, hints: tuple[str, ...]) -> bool:
    if not name:
        return False
    lowered = name.lower()
    return any(h in lowered for h in hints)


def _string_literal_value(node: ast.AST) -> str | None:
    if isinstance(node, ast.Constant) and isinstance(node.value, str):
        return node.value
    return None


# ---------------------------------------------------------------------------
# Classifying individual calls as writes/reads on primary/replica
# ---------------------------------------------------------------------------

@dataclass
class _Operation:
    kind: str  # "write" or "read"
    role: str  # "primary" or "replica"
    confidence: str  # "high" or "low" -- how sure we are of the target match
    target: str | None  # model/table name, or None if unknown
    call: ast.Call
    stmt_index: int


def _using_alias(call: ast.Call) -> str | None:
    """If `call` is `<expr>.using(<alias>)(...)` chained call, or the call
    itself is `.using('x')`, try to extract the alias string.

    We look for a `.using(...)` call anywhere in the attribute chain leading
    to this call, e.g. `Model.objects.using('replica').filter(...)`.
    """
    node: ast.AST = call.func
    while isinstance(node, ast.Attribute):
        node = node.value
    # node is now the root of the chain; walk the chain again collecting Call
    # nodes whose func is an Attribute named "using".
    cursor: ast.AST = call
    while isinstance(cursor, (ast.Call, ast.Attribute)):
        if isinstance(cursor, ast.Call) and isinstance(cursor.func, ast.Attribute):
            if cursor.func.attr == "using" and cursor.args:
                alias = _string_literal_value(cursor.args[0])
                if alias is not None:
                    return alias
            cursor = cursor.func.value
        elif isinstance(cursor, ast.Attribute):
            cursor = cursor.value
        else:
            break
    return None


def _model_name_from_chain(call: ast.Call) -> str | None:
    """For `Model.objects[.using(...)].create(...)`-shaped calls, return
    "Model". Walks the attribute chain down to the leftmost Name.
    """
    node: ast.AST = call.func
    seen_objects = False
    while isinstance(node, ast.Attribute):
        if node.attr == "objects":
            seen_objects = True
        node = node.value
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute):
            node = node.func.value
    if seen_objects and isinstance(node, ast.Name):
        return node.id
    return None


def _table_name_arg(call: ast.Call) -> tuple[str | None, bool]:
    """Best-effort extraction of a table-name-like argument from a raw
    execute()-style call. Returns (name_or_None, is_literal).

    Looks at the first positional argument if it is a string constant
    (SQL text) and tries to pull a bare identifier that looks like a table
    name out of it (very rough heuristic: first identifier-looking token
    after FROM/INTO/UPDATE, case-insensitive). If the argument is not a
    string literal (e.g. a variable holding SQL), returns (None, False).
    """
    if not call.args:
        return None, False
    literal = _string_literal_value(call.args[0])
    if literal is None:
        return None, False
    lowered = literal.lower()
    for kw in ("from", "into", "update"):
        idx = lowered.find(kw + " ")
        if idx != -1:
            rest = literal[idx + len(kw) + 1:].strip()
            token = rest.split()[0] if rest.split() else None
            if token:
                return token.strip('`"[];,'), True
    return None, True


_SQL_WRITE_VERBS = ("insert", "update", "delete")
_SQL_READ_VERBS = ("select",)


def _sql_verb_kind(literal: str) -> str | None:
    """Return "write" or "read" based on the leading SQL verb of a literal
    query string, or None if it can't be determined.
    """
    lowered = literal.strip().lower()
    for verb in _SQL_WRITE_VERBS:
        if lowered.startswith(verb):
            return "write"
    for verb in _SQL_READ_VERBS:
        if lowered.startswith(verb):
            return "read"
    return None


def _classify_operation(call: ast.Call, stmt_index: int) -> _Operation | None:
    func = call.func
    if not isinstance(func, ast.Attribute):
        return None
    method = func.attr

    # --- Django-style Model.objects[.using(...)].<method>(...) ---
    model_name = _model_name_from_chain(call)
    if model_name is not None:
        alias = _using_alias(call)
        if method in _DJANGO_WRITE_METHODS:
            if alias is None or alias in _PRIMARY_ALIASES:
                return _Operation("write", "primary", "high", model_name, call, stmt_index)
            return None  # write explicitly routed elsewhere; not our pattern
        if method in _DJANGO_READ_METHODS:
            if alias in _REPLICA_ALIASES:
                return _Operation("read", "replica", "high", model_name, call, stmt_index)
            return None  # read on primary/unspecified -- not a replica read
        return None

    # --- Django-style instance.save()/.delete() (no .objects chain) ---
    if method in ("save", "delete") and isinstance(func.value, ast.Name):
        # e.g. `user.save()` -- target inferred from the variable name only
        # (low confidence: we cannot see the class of `user` here).
        alias = _using_alias(call)
        if alias is None or alias in _PRIMARY_ALIASES:
            return _Operation("write", "primary", "low", func.value.id, call, stmt_index)

    # --- Named-variable primary/replica connections & SQLAlchemy sessions ---
    base = _base_name(func.value)
    if base is not None:
        target, is_literal = _table_name_arg(call)
        confidence = "high" if is_literal else "low"

        is_primary = _name_has_hint(base, _PRIMARY_NAME_HINTS)
        is_replica = _name_has_hint(base, _REPLICA_NAME_HINTS)

        if method == "execute":
            literal = _string_literal_value(call.args[0]) if call.args else None
            verb_kind = _sql_verb_kind(literal) if literal is not None else None
            if is_primary and verb_kind == "write":
                return _Operation("write", "primary", confidence, target, call, stmt_index)
            if is_replica and (verb_kind == "read" or verb_kind is None):
                return _Operation("read", "replica", confidence, target, call, stmt_index)
            return None

        if is_primary and (method in _SQLA_WRITE_METHODS or method in _DJANGO_WRITE_METHODS):
            return _Operation("write", "primary", confidence, target, call, stmt_index)
        if is_replica and (method in _SQLA_READ_METHODS or method in _DJANGO_READ_METHODS):
            return _Operation("read", "replica", confidence, target, call, stmt_index)

    return None


def _is_lag_handling_call(call: ast.Call) -> bool:
    func = call.func
    name = None
    if isinstance(func, ast.Name):
        name = func.id
    elif isinstance(func, ast.Attribute):
        name = func.attr
    if name is None:
        return False
    lowered = name.lower()
    if "sleep" in lowered:
        return True
    return any(hint in lowered for hint in _LAG_HANDLING_NAME_HINTS)


def _same_target(write_target: str | None, read_target: str | None) -> str:
    """Return "high", "low", or "none" confidence that write/read target the
    same model/table.
    """
    if write_target is None or read_target is None:
        return "low"
    if write_target == read_target:
        return "high"
    if write_target.lower() == read_target.lower():
        return "high"
    # Similar-but-not-identical (e.g. "User" vs "user_profile", or a plural
    #/singular mismatch) -- lower confidence, still worth flagging as RR002.
    w, r = write_target.lower(), read_target.lower()
    if w in r or r in w:
        return "low"
    return "none"


# ---------------------------------------------------------------------------
# Per-function scan
# ---------------------------------------------------------------------------

def _top_level_statements(func_node: ast.AST) -> list[ast.stmt]:
    """Flatten the function body into a simple sequential statement list,
    descending into if/for/while/try/with bodies (but not into nested
    function/class defs), preserving source order. This keeps the proximity
    window meaningful for the common straight-line and lightly-branched
    control flow this heuristic targets -- see DETAILS.md for the documented
    limits (e.g. a write and read on two different branches of an if/else are
    still both linearized and can be paired, which is a disclosed
    false-positive source).
    """
    stmts: list[ast.stmt] = []

    def walk_body(body: list[ast.stmt]) -> None:
        for stmt in body:
            stmts.append(stmt)
            if isinstance(stmt, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef, ast.Lambda)):
                continue
            for field in ("body", "orelse", "finalbody"):
                child_body = getattr(stmt, field, None)
                if isinstance(child_body, list) and child_body and isinstance(child_body[0], ast.stmt):
                    walk_body(child_body)
            for handler in getattr(stmt, "handlers", []) or []:
                walk_body(handler.body)

    body = getattr(func_node, "body", [])
    walk_body(list(body))
    return stmts


def _calls_in_stmt(stmt: ast.stmt):
    for node in ast.walk(stmt):
        if isinstance(node, ast.Call):
            yield node


def _scan_function(func_node: ast.AST, filename: str) -> list[Finding]:
    findings: list[Finding] = []
    func_name = getattr(func_node, "name", "<module>")

    stmts = _top_level_statements(func_node)

    operations: list[_Operation] = []
    lag_handled_between: dict[int, bool] = {}

    for idx, stmt in enumerate(stmts):
        for call in _calls_in_stmt(stmt):
            op = _classify_operation(call, idx)
            if op is not None:
                operations.append(op)

    writes = [op for op in operations if op.kind == "write" and op.role == "primary"]
    reads = [op for op in operations if op.kind == "read" and op.role == "replica"]

    matched_reads: set[int] = set()

    for write in writes:
        for read in reads:
            if id(read) in matched_reads:
                continue
            if read.stmt_index <= write.stmt_index:
                continue
            if read.stmt_index - write.stmt_index > _PROXIMITY_WINDOW:
                continue

            target_confidence = _same_target(write.target, read.target)
            if target_confidence == "none":
                continue

            lag_handled = False
            for i in range(write.stmt_index + 1, read.stmt_index):
                for call in _calls_in_stmt(stmts[i]):
                    if _is_lag_handling_call(call):
                        lag_handled = True
                        break
                if lag_handled:
                    break
            if lag_handled:
                continue

            matched_reads.add(id(read))

            overall_confidence = target_confidence
            if write.confidence == "low" or read.confidence == "low":
                if overall_confidence == "high":
                    overall_confidence = "low"

            if overall_confidence == "high":
                findings.append(
                    Finding(
                        code="RR001",
                        severity="blocker",
                        filename=filename,
                        lineno=read.call.lineno,
                        col=read.call.col_offset + 1,
                        message=(
                            f"read of '{read.target}' from a replica connection "
                            f"follows a write to '{write.target}' on the primary "
                            f"at line {write.call.lineno}, with no lag-handling "
                            "call in between -- the replica may not yet reflect "
                            "the write (replication-lag bug)"
                        ),
                        func_name=func_name,
                    )
                )
            else:
                findings.append(
                    Finding(
                        code="RR002",
                        severity="warning",
                        filename=filename,
                        lineno=read.call.lineno,
                        col=read.call.col_offset + 1,
                        message=(
                            f"possible read-after-write on a replica connection "
                            f"following a write at line {write.call.lineno}, but "
                            "the same-target match is low-confidence (non-literal "
                            "or similar-but-not-identical model/table name) -- "
                            "worth a human glance"
                        ),
                        func_name=func_name,
                    )
                )
            break  # each write pairs with at most one (the nearest) read

    return findings


def scan_source(source: str, filename: str = "<string>") -> list[Finding]:
    """Scan Python source text for write-then-replica-read replication-lag bugs."""
    tree = ast.parse(source, filename=filename)

    findings: list[Finding] = []
    for node in ast.walk(tree):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            findings.extend(_scan_function(node, filename))

    findings.sort(key=lambda f: (f.lineno, f.col))
    return findings


def scan_file(path: str | Path) -> list[Finding]:
    """Scan a Python file on disk for write-then-replica-read replication-lag bugs."""
    path = Path(path)
    source = path.read_text(encoding="utf-8")
    return scan_source(source, filename=str(path))
