"""Core logic for attackgap.

attackgap reads a directory of Sigma detection rules, extracts the MITRE
ATT&CK technique IDs referenced in each rule's `tags:` block, and answers
two questions a detection-engineering team actually needs answered
periodically:

1. Coverage gap: given a target list of ATT&CK technique IDs (e.g. the
   techniques a specific threat actor or ransomware family is known to
   use), which of them have *no* Sigma rule tagged against them at all?

2. Stale references: does any rule tag a technique ID that MITRE has since
   deprecated/revoked (folded into a different, more specific technique)?
   A rule tagged with a deprecated ID silently stops mapping to anything
   meaningful in current ATT&CK Navigator layers and dashboards built from
   the current taxonomy, so it should be re-tagged.

This is a detection-engineering / SOC workflow tool: it operates on
detection *rules* (Sigma YAML) and a threat-coverage taxonomy, not on
application source code, so it does not overlap with the CWE-pattern
source-code linters in the reference catalog.
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field
from pathlib import Path

try:
    import yaml
except ImportError:  # pragma: no cover
    yaml = None

# MITRE ATT&CK technique IDs are of the form T1234 or T1234.001.
_TECHNIQUE_TAG_RE = re.compile(r"^attack\.(t\d{4}(?:\.\d{3})?)$", re.IGNORECASE)


@dataclass
class Rule:
    """A single parsed Sigma rule relevant to attackgap's checks."""

    path: str
    id: str | None
    title: str | None
    technique_ids: set[str] = field(default_factory=set)


# A curated set of MITRE ATT&CK technique IDs that have been deprecated or
# revoked in past ATT&CK releases and folded into a more specific
# replacement technique. This is intentionally a small, hand-verified
# subset (not a live feed) so results are deterministic and offline.
DEPRECATED_TECHNIQUES: dict[str, str] = {
    "T1086": "T1059.001",  # PowerShell -> Command and Scripting Interpreter: PowerShell
    "T1064": "T1059",  # Scripting -> Command and Scripting Interpreter
    "T1035": "T1569.002",  # Service Execution -> System Services: Service Execution
    "T1193": "T1566.001",  # Spearphishing Attachment -> Phishing: Spearphishing Attachment
    "T1192": "T1566.002",  # Spearphishing Link -> Phishing: Spearphishing Link
    "T1194": "T1566.003",  # Spearphishing via Service -> Phishing: Spearphishing via Service
    "T1155": "T1059.002",  # AppleScript -> Command and Scripting Interpreter: AppleScript
    "T1116": "T1553.002",  # Code Signing -> Subvert Trust Controls: Code Signing
    "T1076": "T1021.001",  # Remote Desktop Protocol -> Remote Services: RDP
    "T1043": "T1071.001",  # Commonly Used Port -> Application Layer Protocol: Web Protocols
    "T1023": "T1547.009",  # Shortcut Modification -> Boot or Logon Autostart Execution: Shortcut Modification
    "T1031": "T1543.003",  # Modify Existing Service -> Create or Modify System Process: Windows Service
    "T1060": "T1547.001",  # Registry Run Keys / Startup Folder -> Boot or Logon Autostart Execution
    "T1099": "T1070.006",  # Timestomp -> Indicator Removal: Timestomp
    "T1158": "T1564.001",  # Hidden Files and Directories -> Hide Artifacts: Hidden Files and Directories
}

# Small named coverage profiles: technique IDs commonly associated with a
# threat pattern. These are illustrative starting points, not a live feed;
# users are expected to pass their own --target file for real assessments.
PROFILES: dict[str, list[str]] = {
    "ransomware-core": [
        "T1486",  # Data Encrypted for Impact
        "T1490",  # Inhibit System Recovery
        "T1489",  # Service Stop
        "T1027",  # Obfuscated Files or Information
        "T1059.001",  # PowerShell
        "T1547.001",  # Registry Run Keys / Startup Folder
        "T1021.001",  # Remote Desktop Protocol
        "T1078",  # Valid Accounts
        "T1082",  # System Information Discovery
        "T1560",  # Archive Collected Data
    ],
    "initial-access-core": [
        "T1566.001",
        "T1566.002",
        "T1190",
        "T1078",
        "T1133",
        "T1195",
    ],
}


def _extract_technique_ids(tags: list) -> set[str]:
    found = set()
    for tag in tags or []:
        if not isinstance(tag, str):
            continue
        match = _TECHNIQUE_TAG_RE.match(tag.strip())
        if match:
            found.add(match.group(1).upper())
    return found


def load_rules(rules_dir: str | Path) -> list[Rule]:
    """Parse every .yml/.yaml Sigma rule under ``rules_dir``.

    Files that fail to parse as YAML, or that are not Sigma rules (no
    ``tags`` key), are skipped silently -- this mirrors how Sigma tooling
    tolerates mixed directories (READMEs, non-rule YAML, etc.).
    """
    if yaml is None:  # pragma: no cover
        raise RuntimeError("PyYAML is required: pip install pyyaml")

    rules_dir = Path(rules_dir)
    if not rules_dir.is_dir():
        raise FileNotFoundError(f"Not a directory: {rules_dir}")

    rules: list[Rule] = []
    for path in sorted(rules_dir.rglob("*.yml")) + sorted(rules_dir.rglob("*.yaml")):
        try:
            with open(path, encoding="utf-8") as fh:
                doc = yaml.safe_load(fh)
        except yaml.YAMLError:
            continue
        if not isinstance(doc, dict):
            continue

        technique_ids = _extract_technique_ids(doc.get("tags", []))
        rules.append(
            Rule(
                path=str(path),
                id=doc.get("id"),
                title=doc.get("title"),
                technique_ids=technique_ids,
            )
        )
    return rules


def coverage_gap(rules: list[Rule], target_technique_ids: list[str]) -> dict:
    """Compare rule coverage against a target list of technique IDs.

    Returns a dict with ``covered`` (targets that have >=1 rule tagged),
    ``missing`` (targets with zero rules tagged), and a
    ``coverage_by_technique`` map from technique id to the list of rule
    titles/paths that cover it.
    """
    normalized_targets = [t.upper() for t in target_technique_ids]

    coverage_by_technique: dict[str, list[str]] = {t: [] for t in normalized_targets}
    for rule in rules:
        for tid in rule.technique_ids:
            if tid in coverage_by_technique:
                coverage_by_technique[tid].append(rule.title or rule.path)

    covered = sorted(t for t, r in coverage_by_technique.items() if r)
    missing = sorted(t for t, r in coverage_by_technique.items() if not r)

    return {
        "covered": covered,
        "missing": missing,
        "coverage_by_technique": coverage_by_technique,
        "total_targets": len(normalized_targets),
    }


def stale_techniques(
    rules: list[Rule], deprecated_map: dict[str, str] | None = None
) -> list[dict]:
    """Find rules tagged with a deprecated/revoked ATT&CK technique ID.

    Returns a list of findings, each with the rule, the deprecated id
    found, and the replacement id it should be re-tagged with.
    """
    deprecated_map = deprecated_map if deprecated_map is not None else DEPRECATED_TECHNIQUES

    findings = []
    for rule in rules:
        for tid in sorted(rule.technique_ids):
            if tid in deprecated_map:
                findings.append(
                    {
                        "path": rule.path,
                        "title": rule.title,
                        "id": rule.id,
                        "deprecated_id": tid,
                        "replacement_id": deprecated_map[tid],
                    }
                )
    return findings
