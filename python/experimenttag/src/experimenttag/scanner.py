"""experimenttag - AST-based scanner for un-traced ML experiment-tracking runs.

Detects MLflow/Weights & Biases run-logging blocks that have no git-commit
capture mechanism anywhere in their scope, so the logged metrics/params can
never be traced back to the exact code that produced them.

Scope-grouping heuristic (documented, not a full whole-program dataflow
analysis): calls are grouped into a "run scope" by walking up the AST from
each call site to the *nearest* enclosing ``FunctionDef``/``AsyncFunctionDef``
or ``With``/``AsyncWith`` node. If none exists, the call belongs to a single
module-level scope for the whole file. This matches the two most common
real-world shapes:

    with mlflow.start_run():          # scope = the with-block
        mlflow.log_param(...)

    def train():                      # scope = the function body
        mlflow.log_param(...)

It is intentionally NOT cross-function or cross-file dataflow: a git commit
captured in one function and passed via a global/module-level variable into
another function's tracking calls will not be linked by this tool.
"""

from __future__ import annotations

import ast
from dataclasses import dataclass
from pathlib import Path

# Dotted call names that start/emit an experiment-tracking run.
TRACKING_FUNCS: dict[str, str] = {
    "mlflow.start_run": "mlflow",
    "mlflow.log_param": "mlflow",
    "mlflow.log_metric": "mlflow",
    "wandb.init": "wandb",
    "wandb.log": "wandb",
}

# Calls capable of "attaching" a value to the tracked run (as opposed to just
# printing/using it locally).
ATTACH_FUNCS = {
    "mlflow.log_param",
    "mlflow.log_metric",
    "mlflow.set_tag",
    "wandb.log",
    "wandb.config.update",
}

# Recognizable "shell out to git" call shapes.
GIT_SHELL_FUNCS = {
    "subprocess.check_output",
    "subprocess.run",
    "subprocess.call",
    "subprocess.check_call",
    "subprocess.getoutput",
    "os.popen",
}

SCOPE_NODE_TYPES = (ast.FunctionDef, ast.AsyncFunctionDef, ast.With, ast.AsyncWith)


@dataclass(frozen=True)
class Finding:
    code: str
    severity: str  # "blocker" or "warning"
    file: str
    lineno: int
    scope: str
    platform: str
    message: str

    def __str__(self) -> str:
        return f"{self.file}:{self.lineno}: [{self.code}] ({self.scope}) {self.message}"

    def to_dict(self) -> dict:
        return {
            "code": self.code,
            "severity": self.severity,
            "file": self.file,
            "line": self.lineno,
            "scope": self.scope,
            "platform": self.platform,
            "message": self.message,
        }


def _dotted(node: ast.AST) -> str | None:
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Attribute):
        base = _dotted(node.value)
        if base is None:
            return None
        return f"{base}.{node.attr}"
    return None


def _assign_parents(tree: ast.AST) -> None:
    for node in ast.walk(tree):
        for child in ast.iter_child_nodes(node):
            child.parent = node  # type: ignore[attr-defined]


def _scope_key(node: ast.AST) -> tuple[str, ast.AST | None]:
    """Return (label, scope_node) for the nearest enclosing scope."""
    n = node
    while True:
        parent = getattr(n, "parent", None)
        if parent is None:
            return ("module", None)
        if isinstance(parent, (ast.FunctionDef, ast.AsyncFunctionDef)):
            return (f"function '{parent.name}'", parent)
        if isinstance(parent, (ast.With, ast.AsyncWith)):
            return (f"with-block (line {parent.lineno})", parent)
        n = parent


def _is_git_shell_call(call: ast.Call) -> bool:
    name = _dotted(call.func)
    if name not in GIT_SHELL_FUNCS:
        return False
    if not call.args:
        return False
    arg0 = call.args[0]
    if isinstance(arg0, (ast.List, ast.Tuple)) and arg0.elts:
        first = arg0.elts[0]
        return (
            isinstance(first, ast.Constant)
            and isinstance(first.value, str)
            and first.value.strip() == "git"
        )
    if isinstance(arg0, ast.Constant) and isinstance(arg0.value, str):
        stripped = arg0.value.strip()
        return stripped == "git" or stripped.startswith("git ")
    return False


def _string_key_mentions_git(call: ast.Call) -> bool:
    """Does an attach-style call's literal key argument look git-related?"""
    name = _dotted(call.func)
    if name in ("mlflow.log_param", "mlflow.set_tag", "mlflow.log_metric"):
        if call.args and isinstance(call.args[0], ast.Constant) and isinstance(
            call.args[0].value, str
        ):
            return "git" in call.args[0].value.lower()
        return False
    if name in ("wandb.log", "wandb.config.update"):
        for arg in list(call.args) + [kw.value for kw in call.keywords]:
            if isinstance(arg, ast.Dict):
                for k in arg.keys:
                    if (
                        isinstance(k, ast.Constant)
                        and isinstance(k.value, str)
                        and "git" in k.value.lower()
                    ):
                        return True
        return False
    return False


def _names_used_in_call(call: ast.Call) -> set[str]:
    names: set[str] = set()
    for node in ast.walk(call):
        if isinstance(node, ast.Name) and not isinstance(node.ctx, ast.Store):
            names.add(node.id)
    return names


def _collect_assigned_names(target: ast.expr) -> list[str]:
    if isinstance(target, ast.Name):
        return [target.id]
    if isinstance(target, (ast.Tuple, ast.List)):
        out: list[str] = []
        for elt in target.elts:
            out.extend(_collect_assigned_names(elt))
        return out
    return []


def _parent_scope_key(scope_node: ast.AST | None) -> object:
    """Nearest enclosing scope key for a given scope node (its own parent
    scope), so git-capture calls made earlier in an outer function/module
    are visible to a nested with-block's run."""
    if scope_node is None:
        return None  # module has no parent
    _, parent_scope_node = _scope_key(scope_node)
    return id(parent_scope_node) if parent_scope_node is not None else "module"


def _scan_scope(
    own_calls: list[ast.Call],
    effective_calls: list[ast.Call],
    file_path: str,
    scope_label: str,
    mlflow_autolog: bool,
) -> list[Finding]:
    findings: list[Finding] = []

    tracking_calls = [c for c in own_calls if _dotted(c.func) in TRACKING_FUNCS]
    if not tracking_calls:
        return findings

    calls = effective_calls

    platforms = {TRACKING_FUNCS[_dotted(c.func)] for c in tracking_calls}  # type: ignore[index]

    # 1. Direct attach-with-git-key calls anywhere in scope.
    attached_directly = any(
        _dotted(c.func) in ATTACH_FUNCS and _string_key_mentions_git(c) for c in calls
    )

    # 2. git-shell helper calls, tracking which variables received their result.
    git_shell_calls: list[ast.Call] = [c for c in calls if _is_git_shell_call(c)]

    git_result_vars: set[str] = set()

    # Find assignments whose RHS contains a git-shell call.
    # We need the enclosing statements, so re-walk from the scope root isn't
    # available here (we only have flattened Call lists); instead inspect
    # each git-shell call's ancestor chain for an Assign.
    for gsc in git_shell_calls:
        node: ast.AST | None = gsc
        while node is not None and not isinstance(node, ast.Assign):
            node = getattr(node, "parent", None)
            if isinstance(node, SCOPE_NODE_TYPES):
                node = None
                break
        if isinstance(node, ast.Assign):
            for target in node.targets:
                git_result_vars.update(_collect_assigned_names(target))

    # 3. Does any attach call use a git-shell call inline, or reference a
    #    git_result_var, or reference a git-shell call directly as an arg?
    attached_via_flow = False
    for c in calls:
        if _dotted(c.func) not in ATTACH_FUNCS:
            continue
        # inline git-shell call nested in this attach call's arguments
        for sub in ast.walk(c):
            if sub is not c and isinstance(sub, ast.Call) and _is_git_shell_call(sub):
                attached_via_flow = True
        if git_result_vars and (_names_used_in_call(c) & git_result_vars):
            attached_via_flow = True

    is_clean = attached_directly or attached_via_flow

    if is_clean:
        return findings

    if "mlflow" in platforms and mlflow_autolog:
        # mlflow.autolog() captures git info automatically; treat mlflow-only
        # scopes as clean. wandb calls in the same scope are still evaluated.
        remaining_platforms = platforms - {"mlflow"}
        if not remaining_platforms:
            return findings

    if git_result_vars or any(
        _is_git_shell_call(c) for c in calls
    ):
        # A git-commit-capture call exists somewhere in scope, but it never
        # demonstrably flows into an attach call -> lower-confidence warning.
        first = tracking_calls[0]
        findings.append(
            Finding(
                code="ET002",
                severity="warning",
                file=file_path,
                lineno=first.lineno,
                scope=scope_label,
                platform="/".join(sorted(platforms)),
                message=(
                    "git commit is captured in this scope but does not "
                    "obviously flow into a log_param/log_metric/set_tag/"
                    "wandb.config/wandb.log call attached to the run"
                ),
            )
        )
        return findings

    first = tracking_calls[0]
    findings.append(
        Finding(
            code="ET001",
            severity="blocker",
            file=file_path,
            lineno=first.lineno,
            scope=scope_label,
            platform="/".join(sorted(platforms)),
            message=(
                "experiment-tracking run has no git-commit-capture mechanism "
                "anywhere in scope; results cannot be traced back to source code"
            ),
        )
    )
    return findings


def scan_source(source: str, file_path: str = "<string>") -> list[Finding]:
    tree = ast.parse(source, filename=file_path)
    _assign_parents(tree)

    mlflow_autolog = any(
        isinstance(node, ast.Call) and _dotted(node.func) == "mlflow.autolog"
        for node in ast.walk(tree)
    )

    all_calls = [node for node in ast.walk(tree) if isinstance(node, ast.Call)]

    scopes: dict[object, list[ast.Call]] = {}
    labels: dict[object, str] = {}
    scope_nodes: dict[object, ast.AST | None] = {}
    for call in all_calls:
        label, scope_node = _scope_key(call)
        key = id(scope_node) if scope_node is not None else "module"
        scopes.setdefault(key, []).append(call)
        labels[key] = label
        scope_nodes[key] = scope_node

    def _effective_calls(key: object, seen: set[object]) -> list[ast.Call]:
        if key in seen:
            return []
        seen.add(key)
        result = list(scopes.get(key, []))
        parent_key = _parent_scope_key(scope_nodes.get(key))
        if parent_key is not None:
            result.extend(_effective_calls(parent_key, seen))
        return result

    findings: list[Finding] = []
    for key, own_calls in scopes.items():
        effective = _effective_calls(key, set())
        findings.extend(
            _scan_scope(own_calls, effective, file_path, labels[key], mlflow_autolog)
        )

    findings.sort(key=lambda f: f.lineno)
    return findings


def scan_file(path: str | Path) -> list[Finding]:
    p = Path(path)
    source = p.read_text()
    return scan_source(source, str(p))
