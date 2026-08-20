# Usage

## CLI

### `attackgap coverage <rules_dir> (--profile NAME | --target FILE) [--json]`

Scans every `.yml`/`.yaml` file under `rules_dir` for Sigma `tags:` of the
form `attack.tXXXX` or `attack.tXXXX.YYY`, and compares the union of found
technique IDs against a target list.

Target list sources (exactly one required):

- `--profile NAME` — a built-in named list. Available: `ransomware-core`,
  `initial-access-core`.
- `--target FILE` — a JSON file containing either a bare list of technique
  ID strings, or an object with a `techniques` key holding that list.

```bash
attackgap coverage ./rules --profile ransomware-core
```

```
Rules scanned: 3
Target techniques: 10
Covered: 5
Missing: 5

Missing coverage for:
  T1027
  T1078
  T1082
  T1486
  T1489
  T1490
  T1560
```

With `--json`, prints:

```json
{
  "covered": ["T1021.001", "T1059.001"],
  "missing": ["T1027", "T1078", ...],
  "coverage_by_technique": {
    "T1021.001": ["RDP Login From Unusual Source"],
    "T1027": []
  },
  "total_targets": 10
}
```

Exit code: `1` if any target technique is missing coverage, `0` otherwise.

### `attackgap stale <rules_dir> [--json]`

Finds rules tagged with an ATT&CK technique ID that has since been
deprecated in favor of a more specific replacement.

```bash
attackgap stale ./rules
```

```
Found 1 rule(s) referencing deprecated technique IDs:

  Legacy Service Execution Detection
    file: rules/legacy_service_exec.yml
    T1035 is deprecated -> use T1569.002
```

Exit code: `1` if any stale reference is found, `0` otherwise.

## Python API

```python
from attackgap import load_rules, coverage_gap, stale_techniques

rules = load_rules("./rules")

gap = coverage_gap(rules, ["T1059.001", "T1486", "T1021.001"])
print(gap["missing"])

findings = stale_techniques(rules)
for f in findings:
    print(f["title"], f["deprecated_id"], "->", f["replacement_id"])
```

`load_rules` skips files that aren't valid YAML or aren't dicts; it does
not require a rule to have a `tags:` key (such rules are loaded with an
empty `technique_ids` set).

## Writing a custom target file

```json
{
  "techniques": ["T1566.001", "T1059.001", "T1078", "T1021.001"]
}
```

or simply:

```json
["T1566.001", "T1059.001", "T1078", "T1021.001"]
```
