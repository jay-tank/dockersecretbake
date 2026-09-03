"""agentmemorytaintgap scanner.

Static, AST-only detector for a specific AI-agent memory-safety gap:
a *memory-write* call (something that persists content into a store that
will be read back and fed into a FUTURE prompt as the agent's own trusted
memory) that stores raw content sourced from an untrusted origin (a tool
result, a raw user message, or external fetched content) with no
provenance marker or sanitization step in between.

This is deliberately a pragmatic, heuristic, single-hop, same-function-scope
analysis — NOT full data-flow / taint tracking. See DETAILS.md for the exact
scope and the honest false-positive/false-negative surface that results.
"""

from __future__ import annotations

import ast
from dataclasses import dataclass, field
from pathlib import Path

# ---------------------------------------------------------------------------
# Recognition heuristics (all documented in DETAILS.md / README.md)
# ---------------------------------------------------------------------------

# Method names, called on *any* object, that are recognized memory-write
# call shapes for common agent-memory frameworks (LangChain-shaped) or a
# generic vector-store-as-memory pattern.
MEMORY_WRITE_METHODS = {
    "save_context",
    "add_message",
    "add_user_message",
    "add_ai_message",
}

# Generic vector-store-as-memory methods. Only counted as a memory write
# when called on a variable whose name matches MEMORY_VAR_HINTS below.
VECTOR_STORE_METHODS = {"add", "upsert"}

# Variable-name substrings that mark an object as a long-term memory /
# vector store (heuristic naming signal, not a type check).
MEMORY_VAR_HINTS = ("memory", "mem_store", "long_term")

# Free function / bound method names that look like a custom "remember this"
# helper.
CUSTOM_MEMORY_FUNCS = {"remember", "store_memory", "save_memory"}

# Attribute chains that look like a LangChain memory object's nested
# chat_memory accessor, e.g. `memory.chat_memory.add_user_message(...)`.
CHAT_MEMORY_ATTR = "chat_memory"

# Function/method name substrings that look like a tool invocation.
TOOL_CALL_METHODS = {"run", "invoke"}
TOOL_VAR_HINTS = ("tool",)
TOOL_DECORATOR_NAMES = {"tool"}

# Function/method name substrings that look like the LLM's own generation
# call (its output is the model's own words -> treated as trusted).
LLM_CALL_METHODS = {"invoke", "generate", "predict", "run", "__call__"}
LLM_VAR_HINTS = ("llm", "model", "chat")

# Requests/HTTP-shaped external fetch calls.
HTTP_MODULES = {"requests", "httpx", "aiohttp"}
HTTP_METHODS = {"get", "post", "put", "patch", "delete"}
FETCH_NAMES = {"fetch"}

# Function names that look like sanitization / provenance tagging.
SANITIZE_NAME_SUBSTRINGS = ("sanitize", "clean", "validate", "tag_source", "mark_untrusted")

# Parameter names that look like raw user input.
USER_INPUT_PARAM_HINTS = ("user_input", "user_message", "raw_input", "user_query", "message")


@dataclass
class Finding:
    rule: str
    severity: str  # "blocker" | "warning"
    path: str
    line: int
    col: int
    message: str
    source_line: str = ""

    def __str__(self) -> str:
        tag = "BLOCKER" if self.severity == "blocker" else "WARNING"
        loc = f"{self.path}:{self.line}:{self.col}"
        out = f"{tag}  {self.rule} {loc}   {self.message}"
        if self.source_line:
            out += f"\n        {self.source_line.strip()}"
        return out

    def to_dict(self) -> dict:
        return {
            "rule": self.rule,
            "severity": self.severity,
            "path": self.path,
            "line": self.line,
            "col": self.col,
            "message": self.message,
            "source_line": self.source_line,
        }


def _name_of(node: ast.AST) -> str | None:
    """Best-effort simple name for a Name/Attribute node's base identifier."""
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Attribute):
        return _name_of(node.value)
    return None


def _call_func_name(call: ast.Call) -> str | None:
    """The final attribute/name of the call target, e.g. 'add' for x.y.add(...)."""
    func = call.func
    if isinstance(func, ast.Name):
        return func.id
    if isinstance(func, ast.Attribute):
        return func.attr
    return None


def _decorator_names(func_node: ast.AST) -> set[str]:
    names = set()
    decorators = getattr(func_node, "decorator_list", [])
    for dec in decorators:
        target = dec
        if isinstance(target, ast.Call):
            target = target.func
        name = _call_func_name_or_name(target)
        if name:
            names.add(name)
    return names


def _call_func_name_or_name(node: ast.AST) -> str | None:
    if isinstance(node, ast.Name):
        return node.id
    if isinstance(node, ast.Attribute):
        return node.attr
    return None


def _is_tool_call(call: ast.Call) -> bool:
    """Value came from a tool invocation: `.run()`/`.invoke()` on a
    tool-named variable, or from calling a name that's a `@tool`-decorated
    function elsewhere in the module (handled by caller with tool_func_names)."""
    func = call.func
    if isinstance(func, ast.Attribute) and func.attr in TOOL_CALL_METHODS:
        base_name = _name_of(func.value)
        if base_name and any(hint in base_name.lower() for hint in TOOL_VAR_HINTS):
            return True
    return False


def _is_llm_call(call: ast.Call) -> bool:
    """Value came from the LLM's own generation call -> trusted/safe."""
    func = call.func
    if isinstance(func, ast.Attribute) and func.attr in LLM_CALL_METHODS:
        base_name = _name_of(func.value)
        if base_name and any(hint in base_name.lower() for hint in LLM_VAR_HINTS):
            return True
    return False


def _is_http_fetch_call(call: ast.Call) -> bool:
    func = call.func
    if isinstance(func, ast.Attribute) and func.attr in HTTP_METHODS:
        base_name = _name_of(func.value)
        if base_name and base_name.lower() in HTTP_MODULES:
            return True
    if isinstance(func, ast.Name) and func.id in FETCH_NAMES:
        return True
    return False


def _is_sanitize_call_name(name: str | None) -> bool:
    if not name:
        return False
    lowered = name.lower()
    return any(sub in lowered for sub in SANITIZE_NAME_SUBSTRINGS)


class _FunctionAnalyzer:
    """Analyzes a single function body for memory-write calls and tries to
    trace each write's stored value back to a trusted/untrusted/unknown
    origin, single-hop, within this function's own scope only."""

    def __init__(self, func_node, path: str, source_lines: list[str], tool_func_names: set[str]):
        self.func_node = func_node
        self.path = path
        self.source_lines = source_lines
        self.tool_func_names = tool_func_names
        self.findings: list[Finding] = []
        # var name -> "untrusted" | "trusted" | "unknown" (last assignment wins,
        # this is intentionally simple/local, not a full CFG).
        self.origins: dict[str, str] = {}
        self.sanitized_vars: set[str] = set()
        self.param_names = {a.arg for a in func_node.args.args}

    def analyze(self) -> list[Finding]:
        for stmt in ast.walk(self.func_node):
            if isinstance(stmt, (ast.Assign, ast.AnnAssign)) and stmt.value is not None:
                self._record_assignment(stmt)
            elif isinstance(stmt, ast.Expr) and isinstance(stmt.value, ast.Call):
                self._maybe_record_sanitize_call(stmt.value)

        for stmt in ast.walk(self.func_node):
            if isinstance(stmt, ast.Call):
                self._check_memory_write(stmt)

        return self.findings

    def _record_assignment(self, stmt) -> None:
        targets = stmt.targets if isinstance(stmt, ast.Assign) else [stmt.target]
        value = stmt.value
        origin = self._classify_value_origin(value)
        for t in targets:
            name = _name_of(t)
            if name:
                self.origins[name] = origin

    def _maybe_record_sanitize_call(self, call: ast.Call) -> None:
        name = _call_func_name(call)
        if _is_sanitize_call_name(name):
            for arg in call.args:
                arg_name = _name_of(arg)
                if arg_name:
                    self.sanitized_vars.add(arg_name)

    def _classify_value_origin(self, value: ast.AST) -> str:
        """Classify a single expression's origin as trusted/untrusted/unknown,
        single hop (does not recurse into further variable lookups)."""
        if isinstance(value, ast.Call):
            name = _call_func_name(value)
            if _is_sanitize_call_name(name):
                return "trusted"
            if _is_llm_call(value):
                return "trusted"
            if _is_tool_call(value):
                return "untrusted"
            if _is_http_fetch_call(value):
                return "untrusted"
            if name and name in self.tool_func_names:
                return "untrusted"
            return "unknown"
        if isinstance(value, ast.Name):
            if value.id in self.origins:
                return self.origins[value.id]
            if value.id in self.param_names:
                if any(hint in value.id.lower() for hint in USER_INPUT_PARAM_HINTS):
                    return "untrusted"
                return "unknown"
            return "unknown"
        if isinstance(value, ast.Attribute):
            # e.g. response.text -> resolve the base variable's origin.
            base = _name_of(value)
            if base is not None:
                return self._resolve_name_origin(base)
            return "unknown"
        if isinstance(value, ast.JoinedStr):
            # f-string: inspect embedded values for a clearly untrusted piece.
            classes = set()
            for part in value.values:
                if isinstance(part, ast.FormattedValue):
                    classes.add(self._classify_value_origin(part.value))
            if "untrusted" in classes:
                return "untrusted"
            if classes == {"trusted"}:
                return "trusted"
            return "unknown"
        return "unknown"

    def _resolve_name_origin(self, name: str) -> str:
        if name in self.origins:
            return self.origins[name]
        if name in self.param_names:
            if any(hint in name.lower() for hint in USER_INPUT_PARAM_HINTS):
                return "untrusted"
            return "unknown"
        return "unknown"

    def _resolve_arg_origin(self, arg: ast.AST) -> str:
        """Resolve a memory-write call's argument expression to an origin,
        single hop: either classify it directly, or if it's a bare Name,
        look up how it was last assigned in this function."""
        if isinstance(arg, ast.Name):
            return self._resolve_name_origin(arg.id)
        return self._classify_value_origin(arg)

    def _arg_var_names(self, arg: ast.AST) -> set[str]:
        names = set()
        for node in ast.walk(arg):
            if isinstance(node, ast.Name):
                names.add(node.id)
        return names

    def _all_call_args(self, call: ast.Call) -> list[ast.AST]:
        """The content-bearing argument expression(s) of a memory-write call.

        Only the *last* positional argument is treated as the stored content
        (this matches e.g. `save_context(inputs, outputs)`, where `outputs`
        is what gets remembered as the agent's own record; the leading
        argument(s) are typically bookkeeping like the original input echo),
        plus any keyword arguments. Dict-literal arguments are unwrapped to
        their value expressions (so `{"output": tool_result}` yields
        `tool_result`, not the dict itself)."""
        raw: list[ast.AST] = []
        if call.args:
            raw.append(call.args[-1])
        raw.extend(kw.value for kw in call.keywords)

        leaves: list[ast.AST] = []
        for expr in raw:
            if isinstance(expr, ast.Dict):
                leaves.extend(v for v in expr.values if v is not None)
            else:
                leaves.append(expr)
        return leaves

    def _is_memory_write_call(self, call: ast.Call) -> tuple[bool, list[ast.AST]]:
        """Returns (is_memory_write, candidate content expressions) if this
        call matches a recognized memory-write shape."""
        func = call.func
        if not isinstance(func, ast.Attribute):
            # Free function call: custom memory pattern, e.g. remember(x)
            if isinstance(func, ast.Name) and func.id in CUSTOM_MEMORY_FUNCS:
                return True, self._all_call_args(call)
            return False, []

        method_name = func.attr

        # LangChain-shaped .save_context(...) / .add_message(...) / etc,
        # including nested .chat_memory.add_user_message(...).
        if method_name in MEMORY_WRITE_METHODS:
            return True, self._all_call_args(call)

        # Custom memory pattern as a bound method: obj.remember(...) etc.
        if method_name in CUSTOM_MEMORY_FUNCS:
            return True, self._all_call_args(call)

        # Generic vector-store-as-memory: .add(...)/.upsert(...) on a
        # memory-hinted variable name.
        if method_name in VECTOR_STORE_METHODS:
            base_name = _name_of(func.value)
            if base_name and any(hint in base_name.lower() for hint in MEMORY_VAR_HINTS):
                return True, self._all_call_args(call)

        return False, []

    def _check_memory_write(self, call: ast.Call) -> None:
        is_write, args = self._is_memory_write_call(call)
        if not is_write:
            return

        line = call.lineno
        col = call.col_offset
        src_line = self.source_lines[line - 1] if 0 < line <= len(self.source_lines) else ""

        if not args:
            return  # nothing to trace

        all_arg_names: set[str] = set()
        for arg in args:
            all_arg_names |= self._arg_var_names(arg)
        if all_arg_names & self.sanitized_vars:
            return  # short-circuit: sanitized/tagged before the write

        origins = {self._resolve_arg_origin(arg) for arg in args}
        if "untrusted" in origins:
            origin = "untrusted"
        elif "unknown" in origins:
            origin = "unknown"
        else:
            origin = "trusted"

        if origin == "untrusted":
            self.findings.append(
                Finding(
                    rule="AT001",
                    severity="blocker",
                    path=self.path,
                    line=line,
                    col=col,
                    message=(
                        "Memory-write call stores content traced back to an untrusted "
                        "origin (tool output / external fetch / raw user input) with no "
                        "sanitization or provenance-tagging call in this function "
                        "(agent memory poisoning risk)."
                    ),
                    source_line=src_line,
                )
            )
        elif origin == "unknown":
            self.findings.append(
                Finding(
                    rule="AT002",
                    severity="warning",
                    path=self.path,
                    line=line,
                    col=col,
                    message=(
                        "Memory-write call stores a value whose origin could not be "
                        "confidently traced (parameter with no clear origin signal, or "
                        "a more-than-one-hop assignment chain) — worth a human glance."
                    ),
                    source_line=src_line,
                )
            )
        # origin == "trusted" -> no finding (e.g. the LLM's own generated response)


def _collect_tool_func_names(tree: ast.AST) -> set[str]:
    """Collect names of functions decorated with a recognizable @tool
    decorator anywhere in the module, so calls to them elsewhere can be
    classified as untrusted tool output."""
    names = set()
    for node in ast.walk(tree):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            if TOOL_DECORATOR_NAMES & _decorator_names(node):
                names.add(node.name)
    return names


def scan_source(source: str, path: str = "<string>") -> list[Finding]:
    tree = ast.parse(source, filename=path)
    source_lines = source.splitlines()
    tool_func_names = _collect_tool_func_names(tree)

    findings: list[Finding] = []
    for node in ast.walk(tree):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            analyzer = _FunctionAnalyzer(node, path, source_lines, tool_func_names)
            findings.extend(analyzer.analyze())

    findings.sort(key=lambda f: (f.line, f.col))
    return findings


def scan_file(path: str | Path) -> list[Finding]:
    p = Path(path)
    source = p.read_text(encoding="utf-8")
    return scan_source(source, path=str(path))
