"""Extract documented parameter names from a docstring.

Supports the three docstring styles used in practice:

- Google style::

    Args:
        name (str): description
        other: description

- NumPy style::

    Parameters
    ----------
    name : str
        description

- Sphinx / reST style::

    :param name: description
    :param str other: description

Only the *names* of documented parameters are extracted -- docparity
compares names against the real signature, it does not attempt to
validate types or descriptions.
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field


@dataclass
class ParsedDocstring:
    documented_params: list[str] = field(default_factory=list)
    has_params_section: bool = False


_GOOGLE_SECTION_RE = re.compile(
    r"^\s*(Args|Arguments|Parameters)\s*:\s*$", re.MULTILINE
)
_GOOGLE_PARAM_RE = re.compile(
    r"^\s{2,}(\*{0,2}[A-Za-z_][A-Za-z0-9_]*)\s*(\(.*?\))?\s*:", re.MULTILINE
)
_GOOGLE_SECTION_STOP_RE = re.compile(
    r"^\s*(Returns|Yields|Raises|Examples?|Note|Notes|Attributes)\s*:\s*$",
    re.MULTILINE,
)

_NUMPY_SECTION_RE = re.compile(
    r"^\s*Parameters\s*\n\s*-{3,}\s*$", re.MULTILINE
)
_NUMPY_PARAM_RE = re.compile(
    r"^([A-Za-z_][A-Za-z0-9_]*(?:\s*,\s*[A-Za-z_][A-Za-z0-9_]*)*)\s*(:.*)?$"
)
_NUMPY_SECTION_STOP_RE = re.compile(
    r"^\s*(Returns|Yields|Raises|Examples?|Notes?|Attributes)\s*\n\s*-{3,}\s*$",
    re.MULTILINE,
)

_SPHINX_PARAM_RE = re.compile(
    r"^\s*:param\s+(?:[A-Za-z_][A-Za-z0-9_.\[\]]*\s+)?\*{0,2}([A-Za-z_][A-Za-z0-9_]*)\s*:",
    re.MULTILINE,
)


def _extract_google(doc: str) -> list[str] | None:
    m = _GOOGLE_SECTION_RE.search(doc)
    if not m:
        return None
    start = m.end()
    stop_m = _GOOGLE_SECTION_STOP_RE.search(doc, pos=start)
    end = stop_m.start() if stop_m else len(doc)
    section = doc[start:end]
    return [pm.group(1).lstrip("*") for pm in _GOOGLE_PARAM_RE.finditer(section)]


def _extract_numpy(doc: str) -> list[str] | None:
    m = _NUMPY_SECTION_RE.search(doc)
    if not m:
        return None
    start = m.end()
    stop_m = _NUMPY_SECTION_STOP_RE.search(doc, pos=start)
    end = stop_m.start() if stop_m else len(doc)
    section = doc[start:end]
    names: list[str] = []
    for raw_line in section.splitlines():
        line = raw_line.strip()
        if not line:
            continue
        # Only lines that look like "name : type" or "name" (not indented
        # description text, which NumPy style indents further than the name).
        indent = len(raw_line) - len(raw_line.lstrip(" "))
        if indent > 4:
            continue
        pm = _NUMPY_PARAM_RE.match(line)
        if pm:
            for n in pm.group(1).split(","):
                names.append(n.strip())
    return names


def _extract_sphinx(doc: str) -> list[str] | None:
    names = [pm.group(1) for pm in _SPHINX_PARAM_RE.finditer(doc)]
    return names or None


def parse_docstring(doc: str | None) -> ParsedDocstring:
    """Parse a docstring and return the set of documented parameter names.

    Returns an empty, ``has_params_section=False`` result when no
    recognizable parameter section is found. docparity intentionally does
    not flag functions with no params section at all -- only functions
    that already document *some* parameters but have drifted from the
    real signature.
    """
    if not doc:
        return ParsedDocstring()

    for extractor in (_extract_google, _extract_numpy, _extract_sphinx):
        names = extractor(doc)
        if names is not None:
            return ParsedDocstring(documented_params=names, has_params_section=True)

    return ParsedDocstring()
