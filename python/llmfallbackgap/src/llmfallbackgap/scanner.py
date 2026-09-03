"""Scanner for LLM completion/chat calls that have no cross-provider fallback.

The scanner parses source with the standard-library ``ast`` module and
**never imports or executes the target code**. It flags an LLM call site
that has no mechanism to fall back to a SECOND, DIFFERENT provider or
model when the primary call fails. This is a distinct concern from
same-provider *retry*: retrying the same call during a provider-wide
outage (a regional degradation, an account-level rate-limit event, a
full API incident) just retries into the same failure. A resilient
integration falls back to a different provider/model, or routes through
a library-level multi-provider router.

Rules:
  LF001 (blocker) -- an LLM call has NO ``try``/``except`` around it at
      all, and is not routed through a litellm ``Router`` constructed
      with ``fallbacks=`` anywhere in the file. A single provider failure
      propagates as an unhandled exception with zero resilience.
  LF002 (warning) -- the call IS wrapped in a ``try``/``except``, but the
      ``except`` handler body does not contain a detectably-different
      second LLM call (different client/root variable, or a different
      literal ``model=``/``engine=`` string). This is retry-or-log
      behaviour, not cross-provider fallback. Lower confidence: the
      except handler may call a fallback function defined elsewhere that
      this single-file heuristic cannot see (documented limitation).

Detection scope (honest, matches retryless's attribution style): a call
is treated as an LLM call only when its method path matches a known SDK
shape (OpenAI, Anthropic, litellm, Cohere, Google GenAI) **and** it
carries an anchoring keyword (``messages=``/``message=``/``prompt=``/
``input=``/``contents=``/``model=``). A bare ``.create()`` is never
flagged. litellm's own ``Router(..., fallbacks=[...])`` is recognised as
a safe, library-level fallback mechanism for every call routed through
that router variable -- the tool's job is to flag the *absence* of any
such mechanism, not to prescribe one specific library.
"""

from __future__ import annotations

import ast
import os
from dataclasses import dataclass
from typing import Callable, Dict, List, Optional, Set, Tuple

LF001 = "LF001"
LF002 = "LF002"
BLOCKER = "blocker"
WARN = "warn"

# Inline suppression: either marker on a flagged line skips it.
INLINE_IGNORE = "llmfallbackgap: ignore"
NOQA = "noqa"

# Keyword args that anchor a call as a genuine LLM request (low false positives).
_ANCHOR_KWARGS = {"messages", "message", "prompt", "input", "contents", "model"}
# Keyword args carrying a model/provider literal, used to distinguish two calls.
_MODEL_KWARGS = {"model", "engine"}

_FIX_LF001 = (
    "Add a cross-provider fallback: wrap the call in try/except and call a "
    "DIFFERENT provider or model in the except block (e.g. primary=Anthropic, "
    "fallback=OpenAI), or route the call through litellm's Router with "
    "fallbacks=[...] configured. A same-provider retry does not help during a "
    "provider-wide outage or rate-limit event."
)
_FIX_LF002 = (
    "This except handler retries the same call or only logs/re-raises -- it is "
    "not a cross-provider fallback. Call a DIFFERENT provider or model in the "
    "except block, or route through litellm's Router with fallbacks=[...]."
)


@dataclass
class Finding:
    file: str
    line: int
    col: int
    rule: str
    severity: str
    message: str
    fix: str

    def to_dict(self) -> dict:
        return {
            "file": self.file,
            "line": self.line,
            "col": self.col,
            "rule": self.rule,
            "severity": self.severity,
            "message": self.message,
            "fix": self.fix,
        }

    def __str__(self) -> str:
        tag = "BLOCKER" if self.severity == BLOCKER else "WARN"
        return (
            f"{self.file}:{self.line}:{self.col}: [{tag} {self.rule}] "
            f"{self.message}"
        )


# ---------------------------------------------------------------------------
# Call-shape classification (match on the trailing attribute path)
# ---------------------------------------------------------------------------
def _attr_chain(func: ast.AST) -> Tuple[Tuple[str, ...], Optional[str]]:
    """Return (trailing attribute names, root Name id) for a call target.

    ``client.chat.completions.create`` -> (("chat", "completions", "create"),
    "client"). A bare ``func(...)`` (ast.Name) yields ((), None)."""
    parts: List[str] = []
    cur = func
    while isinstance(cur, ast.Attribute):
        parts.append(cur.attr)
        cur = cur.value
    parts.reverse()
    root = cur.id if isinstance(cur, ast.Name) else None
    return tuple(parts), root


_CHAT_SUFFIXES = (
    ("chat", "completions", "create"),   # OpenAI
    ("responses", "create"),             # OpenAI Responses API
    ("messages", "create"),              # Anthropic
    ("messages", "stream"),              # Anthropic streaming
    ("completions", "create"),           # OpenAI legacy client / Anthropic
)
_COHERE_CHAT = {"chat", "generate"}      # Cohere client
_GOOGLE_CHAT = {"generate_content"}      # Google GenAI
_LITELLM_CHAT = {"completion", "acompletion"}


def _ends_with(path: Tuple[str, ...], suffix: Tuple[str, ...]) -> bool:
    return len(path) >= len(suffix) and path[-len(suffix):] == suffix


def _classify(func: ast.AST, router_vars: Optional[Dict[str, bool]] = None) -> Optional[str]:
    """Return a human label for an LLM call target, or None if not recognised.

    ``router_vars`` (name -> has_fallbacks) lets a call routed through a
    known ``Router`` variable (``router.completion(...)``) be recognised as
    a litellm call, in addition to the module-level ``litellm.completion``
    shape."""
    path, root = _attr_chain(func)
    if not path:  # bare function call (ast.Name) -- nothing to attribute
        return None
    tail = path[-1]

    for suffix in _CHAT_SUFFIXES:
        if _ends_with(path, suffix):
            return f"an LLM .{'.'.join(suffix)}(...) call"
    if root == "openai" and path in (("ChatCompletion", "create"), ("Completion", "create")):
        return f"a legacy openai.{path[0]}.create(...) call"
    if tail in _GOOGLE_CHAT:
        return "a Google .generate_content(...) call"
    if root == "litellm" and tail in _LITELLM_CHAT:
        return f"a litellm.{tail}(...) call"
    if router_vars is not None and root in router_vars and tail in _LITELLM_CHAT:
        return f"a litellm Router .{tail}(...) call"
    if tail in _COHERE_CHAT:
        return f"a Cohere .{tail}(...) call"

    return None


def _has_anchor_kwarg(call: ast.Call) -> bool:
    return any(kw.arg in _ANCHOR_KWARGS for kw in call.keywords if kw.arg)


def _model_literal(call: ast.Call) -> Optional[str]:
    """Return the literal string value of a model=/engine= kwarg, if any."""
    for kw in call.keywords:
        if kw.arg in _MODEL_KWARGS and isinstance(kw.value, ast.Constant):
            if isinstance(kw.value.value, str):
                return kw.value.value
    return None


class _CallSite:
    __slots__ = ("node", "label", "root", "model")

    def __init__(self, node: ast.Call, label: str, root: Optional[str], model: Optional[str]):
        self.node = node
        self.label = label
        self.root = root
        self.model = model


def _find_llm_calls(node: ast.AST, router_vars: Optional[Dict[str, bool]] = None) -> List[_CallSite]:
    """Find every classified, anchored LLM call anywhere under ``node``."""
    out: List[_CallSite] = []
    for child in ast.walk(node):
        if isinstance(child, ast.Call):
            label = _classify(child.func, router_vars)
            if label is None or not _has_anchor_kwarg(child):
                continue
            _, root = _attr_chain(child.func)
            out.append(_CallSite(child, label, root, _model_literal(child)))
    return out


# ---------------------------------------------------------------------------
# litellm Router(..., fallbacks=[...]) detection
# ---------------------------------------------------------------------------
def _collect_router_vars(tree: ast.AST) -> Dict[str, bool]:
    """Map ``name -> has_fallbacks`` for every ``name = Router(...)`` assign.

    Matches both ``Router(...)`` and ``litellm.Router(...)`` constructor
    shapes. A router variable is recognised (so calls like
    ``router.completion(...)`` are attributed as litellm calls) whether or
    not ``fallbacks=`` is present; ``has_fallbacks`` says whether calls
    through it are safely routed."""
    routers: Dict[str, bool] = {}
    for node in ast.walk(tree):
        if not isinstance(node, ast.Assign) or not isinstance(node.value, ast.Call):
            continue
        call = node.value
        path, _ = _attr_chain(call.func)
        is_router_ctor = (path and path[-1] == "Router") or (
            isinstance(call.func, ast.Name) and call.func.id == "Router"
        )
        if not is_router_ctor:
            continue
        has_fallbacks = any(kw.arg == "fallbacks" for kw in call.keywords)
        for target in node.targets:
            if isinstance(target, ast.Name):
                routers[target.id] = has_fallbacks
    return routers


# ---------------------------------------------------------------------------
# try/except body tracking
# ---------------------------------------------------------------------------
def _walk_with_try_context(
    node: ast.AST,
    on_call: Callable[[ast.Call, List[ast.Try]], None],
    try_stack: Optional[List[ast.Try]] = None,
    in_handler: bool = False,
) -> None:
    """Recurse through ``node``, calling ``on_call(call, try_stack)`` for
    every ``ast.Call`` NOT lexically inside an ``except`` handler body,
    where ``try_stack`` is the list of enclosing ``Try`` nodes whose
    ``body`` (NOT ``handlers``/``orelse``/``finalbody``) the call is
    lexically inside, innermost last.

    Calls inside an ``except`` handler are deliberately excluded from
    ``on_call`` -- they are themselves candidate fallback calls (examined
    separately via ``_find_llm_calls`` on the handler), not primary calls
    that need their own fallback in v0.1's single-hop scope."""
    if try_stack is None:
        try_stack = []

    if isinstance(node, ast.Try):
        inner_stack = try_stack + [node]
        for child in node.body:
            _walk_with_try_context(child, on_call, inner_stack, in_handler)
        for handler in node.handlers:
            _walk_with_try_context(handler, on_call, try_stack, True)
        for child in node.orelse:
            _walk_with_try_context(child, on_call, try_stack, in_handler)
        for child in node.finalbody:
            _walk_with_try_context(child, on_call, try_stack, in_handler)
        return

    if isinstance(node, ast.Call) and not in_handler:
        on_call(node, try_stack)

    for child in ast.iter_child_nodes(node):
        _walk_with_try_context(child, on_call, try_stack, in_handler)


def _sites_differ(primary: _CallSite, candidate: _CallSite) -> bool:
    """True if ``candidate`` looks like a genuinely different provider/model
    call from ``primary`` -- a different client/root variable, or a
    different literal model/provider string."""
    if primary.root is not None and candidate.root is not None:
        if primary.root != candidate.root:
            return True
    elif primary.root != candidate.root:
        # one has a root and the other doesn't (e.g. module-level litellm
        # call vs a bare/other-shaped call) -- treat as different.
        return True

    if primary.model is not None and candidate.model is not None:
        if primary.model != candidate.model:
            return True

    return False


# ---------------------------------------------------------------------------
# Public scan
# ---------------------------------------------------------------------------
def _scan_python(source: str, filename: str) -> List[Finding]:
    tree = ast.parse(source, filename=filename)
    router_vars = _collect_router_vars(tree)
    findings: List[Finding] = []

    def on_call(call: ast.Call, try_stack: List[ast.Try]) -> None:
        label = _classify(call.func, router_vars)
        if label is None or not _has_anchor_kwarg(call):
            return
        _, root = _attr_chain(call.func)

        if root is not None and router_vars.get(root) is True:
            return  # routed through a litellm Router with fallbacks= configured

        primary = _CallSite(call, label, root, _model_literal(call))

        if not try_stack:
            findings.append(
                Finding(
                    file=filename,
                    line=call.lineno,
                    col=call.col_offset + 1,
                    rule=LF001,
                    severity=BLOCKER,
                    message=(
                        f"{label} has no try/except around it and is not routed "
                        "through a litellm Router with fallbacks= -- a primary "
                        "provider failure has zero fallback and propagates "
                        "unhandled."
                    ),
                    fix=_FIX_LF001,
                )
            )
            return

        innermost_try = try_stack[-1]
        candidates: List[_CallSite] = []
        for handler in innermost_try.handlers:
            candidates.extend(_find_llm_calls(handler, router_vars))

        if any(_sites_differ(primary, c) for c in candidates):
            return  # a genuinely different provider/model call in the except block

        findings.append(
            Finding(
                file=filename,
                line=call.lineno,
                col=call.col_offset + 1,
                rule=LF002,
                severity=WARN,
                message=(
                    f"{label} is wrapped in try/except, but the except handler "
                    "does not contain a detectably different provider/model "
                    "call -- this looks like same-provider retry or "
                    "log-and-raise, not a cross-provider fallback."
                ),
                fix=_FIX_LF002,
            )
        )

    _walk_with_try_context(tree, on_call)
    return _apply_inline_ignore(findings, source)


def _line_suppresses(line: str, rule: str) -> bool:
    """True if a trailing comment on ``line`` silences ``rule``.

    Honours ``# llmfallbackgap: ignore`` (silences any rule), a bare
    ``# noqa`` (silences everything), and a targeted ``# noqa: LF001``
    (this rule only)."""
    if INLINE_IGNORE in line:
        return True
    idx = line.find(NOQA)
    if idx == -1:
        return False
    rest = line[idx + len(NOQA):].lstrip()
    if not rest.startswith(":"):
        return True
    return rule in rest


def _apply_inline_ignore(findings: List[Finding], source: str) -> List[Finding]:
    lines = source.splitlines()
    kept: List[Finding] = []
    for f in findings:
        idx = f.line - 1
        if 0 <= idx < len(lines) and _line_suppresses(lines[idx], f.rule):
            continue
        kept.append(f)
    return kept


PY_EXT = ".py"
_SKIP_DIRS = {".git", "__pycache__", ".venv", "venv", "node_modules", "build", "dist", ".tox"}


def scan_source(source: str, filename: str = "<string>") -> List[Finding]:
    """Scan one Python source string and return sorted findings."""
    findings = _scan_python(source, filename)
    findings.sort(key=lambda f: (f.line, f.col, f.rule))
    return findings


def scan_file(path: str) -> List[Finding]:
    """Scan a single Python file on disk and return sorted findings."""
    with open(path, "r", encoding="utf-8") as fh:
        source = fh.read()
    return scan_source(source, filename=str(path))


def iter_python_files(paths: List[str]) -> List[str]:
    files: List[str] = []
    for raw in paths:
        if os.path.isdir(raw):
            for root, dirs, names in os.walk(raw):
                dirs[:] = [d for d in dirs if d not in _SKIP_DIRS]
                for name in sorted(names):
                    if name.endswith(PY_EXT):
                        files.append(os.path.join(root, name))
        elif raw.endswith(PY_EXT):
            files.append(raw)
    return sorted(files)
