"""attackgap: coverage-gap analysis for Sigma detection rules against MITRE ATT&CK."""

from .core import (
    DEPRECATED_TECHNIQUES,
    PROFILES,
    Rule,
    coverage_gap,
    load_rules,
    stale_techniques,
)

__version__ = "0.1.0"

__all__ = [
    "Rule",
    "load_rules",
    "coverage_gap",
    "stale_techniques",
    "DEPRECATED_TECHNIQUES",
    "PROFILES",
]
