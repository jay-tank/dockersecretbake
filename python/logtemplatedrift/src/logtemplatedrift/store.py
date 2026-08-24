"""Load an exported log-template store.

Two input formats are supported. See DETAILS.md for the exact honesty
statement about robustness of each:

1. **Plain template list** (primary, robustly supported): a JSON or YAML
   document that is either a bare list of template strings, or an object
   with a `"templates"` key holding that list. This is the format this
   project documents and recommends producing from your own pipeline
   (e.g. by dumping `template_miner.drain.clusters` template strings).

   Example JSON::

       {"templates": ["User <*> logged in from <*>", "Shutting down"]}

2. **Drain3 native persistence snapshot** (best-effort bonus support): the
   JSON blob produced by `drain3.persistence_handler` implementations via
   `TemplateMiner.drain.clusters` serialization (jsonpickle-based). Drain3's
   own snapshot is a jsonpickle dump of live Python objects (the drain tree,
   `LogCluster` instances, etc.) and its exact shape has changed across
   Drain3 releases and depends on which persistence handler produced it.
   Rather than depend on jsonpickle or hard-code one version's object
   graph, this loader does a best-effort recursive walk of the parsed JSON
   looking for the well-known cluster fields Drain3 documents in its
   change-event output (`template_mined`, or a `log_template_tokens` list
   that can be joined with the same `<*>` wildcard Drain3 itself uses).
   This is NOT a guaranteed-complete parse of every Drain3 snapshot
   variant -- treat it as a convenience for common cases, and prefer the
   plain template list format for CI reliability.
"""

from __future__ import annotations

import json
from dataclasses import dataclass
from pathlib import Path

try:
    import yaml  # type: ignore

    _HAS_YAML = True
except ImportError:  # pragma: no cover - yaml is optional
    _HAS_YAML = False

WILDCARD = "<*>"


@dataclass
class TemplateStore:
    templates: list[str]
    format: str  # "plain-list" or "drain3-snapshot"


class TemplateStoreError(ValueError):
    """Raised when a template store file cannot be parsed."""


def _parse_document(text: str, path: Path) -> object:
    suffix = path.suffix.lower()
    if suffix in (".yaml", ".yml"):
        if not _HAS_YAML:
            raise TemplateStoreError(
                f"{path}: PyYAML is required to read .yaml/.yml template stores "
                "(install with `pip install pyyaml`)"
            )
        return yaml.safe_load(text)
    try:
        return json.loads(text)
    except json.JSONDecodeError as exc:
        if _HAS_YAML:
            try:
                return yaml.safe_load(text)
            except Exception:
                pass
        raise TemplateStoreError(f"{path}: could not parse as JSON: {exc}") from exc


def _extract_plain_list(data: object) -> list[str] | None:
    if isinstance(data, list) and all(isinstance(item, str) for item in data):
        return list(data)
    if isinstance(data, dict) and isinstance(data.get("templates"), list):
        templates = data["templates"]
        if all(isinstance(item, str) for item in templates):
            return list(templates)
    return None


def _walk_for_drain3_templates(data: object, found: list[str]) -> None:
    """Best-effort recursive walk for Drain3-shaped cluster records."""
    if isinstance(data, dict):
        template_mined = data.get("template_mined")
        if isinstance(template_mined, str):
            found.append(template_mined)
        else:
            tokens = data.get("log_template_tokens")
            if isinstance(tokens, list) and all(isinstance(t, str) for t in tokens):
                found.append(" ".join(tokens))
        for value in data.values():
            _walk_for_drain3_templates(value, found)
    elif isinstance(data, list):
        for item in data:
            _walk_for_drain3_templates(item, found)


def load_template_store(path: str | Path) -> TemplateStore:
    """Load a template store from `path`, auto-detecting its format."""
    path = Path(path)
    text = path.read_text(encoding="utf-8")
    data = _parse_document(text, path)

    plain = _extract_plain_list(data)
    if plain is not None:
        return TemplateStore(templates=plain, format="plain-list")

    found: list[str] = []
    _walk_for_drain3_templates(data, found)
    if found:
        # De-duplicate while preserving order.
        seen: set[str] = set()
        deduped = []
        for t in found:
            if t not in seen:
                seen.add(t)
                deduped.append(t)
        return TemplateStore(templates=deduped, format="drain3-snapshot")

    raise TemplateStoreError(
        f"{path}: recognized neither the plain template-list format "
        "({'templates': [...]}) nor a Drain3-shaped snapshot "
        "(no 'template_mined' or 'log_template_tokens' fields found)"
    )
