import pytest

from sigmawane.core import (
    DEPRECATED_TECHNIQUES,
    Rule,
    coverage_gap,
    load_rules,
    stale_techniques,
)


def _write_rule(tmp_path, name, tags):
    tags_yaml = "\n".join(f"  - {t}" for t in tags)
    content = (
        f"title: {name}\n"
        f"id: {name}\n"
        "logsource:\n"
        "  category: process_creation\n"
        "detection:\n"
        "  selection:\n"
        "    Image: foo.exe\n"
        "  condition: selection\n"
        "tags:\n"
        f"{tags_yaml}\n"
    )
    path = tmp_path / f"{name}.yml"
    path.write_text(content, encoding="utf-8")
    return path


def test_load_rules_extracts_technique_ids(tmp_path):
    _write_rule(tmp_path, "rule_a", ["attack.execution", "attack.t1059.001"])
    _write_rule(tmp_path, "rule_b", ["attack.t1021.001"])

    rules = load_rules(tmp_path)

    assert len(rules) == 2
    by_id = {r.id: r for r in rules}
    assert by_id["rule_a"].technique_ids == {"T1059.001"}
    assert by_id["rule_b"].technique_ids == {"T1021.001"}


def test_load_rules_skips_non_rule_yaml(tmp_path):
    (tmp_path / "notes.yml").write_text("just: some notes\n", encoding="utf-8")
    _write_rule(tmp_path, "rule_a", ["attack.t1059.001"])

    rules = load_rules(tmp_path)

    # notes.yml has no 'tags' -> still loaded as a Rule with empty technique_ids
    assert len(rules) == 2
    empty = [r for r in rules if not r.technique_ids]
    assert len(empty) == 1


def test_load_rules_missing_dir_raises(tmp_path):
    with pytest.raises(FileNotFoundError):
        load_rules(tmp_path / "does_not_exist")


def test_coverage_gap_reports_missing_and_covered():
    rules = [
        Rule(path="a.yml", id="a", title="Rule A", technique_ids={"T1059.001"}),
        Rule(path="b.yml", id="b", title="Rule B", technique_ids={"T1486"}),
    ]
    result = coverage_gap(rules, ["T1059.001", "T1486", "T1021.001"])

    assert result["covered"] == ["T1059.001", "T1486"]
    assert result["missing"] == ["T1021.001"]
    assert result["total_targets"] == 3
    assert result["coverage_by_technique"]["T1059.001"] == ["Rule A"]


def test_coverage_gap_case_insensitive_targets():
    rules = [Rule(path="a.yml", id="a", title="Rule A", technique_ids={"T1059.001"})]
    result = coverage_gap(rules, ["t1059.001"])
    assert result["covered"] == ["T1059.001"]
    assert result["missing"] == []


def test_stale_techniques_flags_deprecated_ids():
    rules = [
        Rule(path="a.yml", id="a", title="Rule A", technique_ids={"T1059.001"}),
        Rule(path="b.yml", id="b", title="Rule B", technique_ids={"T1035"}),
    ]
    findings = stale_techniques(rules)

    assert len(findings) == 1
    assert findings[0]["deprecated_id"] == "T1035"
    assert findings[0]["replacement_id"] == DEPRECATED_TECHNIQUES["T1035"]
    assert findings[0]["title"] == "Rule B"


def test_stale_techniques_no_findings_when_all_current():
    rules = [Rule(path="a.yml", id="a", title="Rule A", technique_ids={"T1059.001"})]
    assert stale_techniques(rules) == []


def test_stale_techniques_custom_map():
    rules = [Rule(path="a.yml", id="a", title="Rule A", technique_ids={"T9999"})]
    findings = stale_techniques(rules, deprecated_map={"T9999": "T0001"})
    assert len(findings) == 1
    assert findings[0]["replacement_id"] == "T0001"
