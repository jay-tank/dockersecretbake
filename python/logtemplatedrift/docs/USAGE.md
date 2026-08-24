# Usage

## CLI

```bash
logtemplatedrift <path> [<path> ...] --template-store <store-file> [--json] [--strict]
```

- `<path>` -- one or more files or directories. Directories are scanned
  recursively for `*.py` files.
- `--template-store` -- required. Path to a JSON or YAML template store
  (see below for supported formats).
- `--json` -- emit findings as a JSON array instead of text lines.
- `--strict` -- also exit `1` when only LT002 (close-match) findings are
  present. Without `--strict`, LT002 findings are still printed but do
  not fail the run.

Exit codes:

| Code | Meaning |
|------|---------|
| 0    | No LT001 findings (LT002 allowed unless `--strict`) |
| 1    | An LT001 finding present, or `--strict` and any finding present |
| 2    | No Python files found, a file failed to parse, or the template store could not be loaded |

## Template store formats

### Plain template list

```json
{
  "templates": [
    "User <*> logged in from <*>",
    "Shutting down",
    "Payment of <*> processed for order <*>"
  ]
}
```

A bare JSON array `["...", "..."]` is also accepted, as is the equivalent
in YAML (`.yaml`/`.yml` extension, requires `pyyaml` installed).

### Drain3 snapshot (best-effort)

A JSON file containing Drain3-shaped records with a `template_mined`
string field or a `log_template_tokens` list field, found anywhere in the
document via recursive search. See [DETAILS.md](../DETAILS.md) for
exactly how robust this path is.

## Example

```
$ logtemplatedrift examples/drifted_example.py --template-store examples/template_store.json
examples/drifted_example.py:5: LT001: log statement template 'User <*> authenticated via SSO token <*>' has no match in the template store (new or drifted log line)
```

## CI integration

```yaml
- name: Check log-template drift
  run: logtemplatedrift src/ --template-store templates.json
```

A non-zero exit fails the step when a log statement's derived template no
longer matches anything in the exported template store.

## Library API

```python
from logtemplatedrift import extract_log_statements, load_template_store, check_statements, check_statement

source = open("mymodule.py").read()
statements = extract_log_statements(source, filename="mymodule.py")

store = load_template_store("templates.json")

findings = check_statements(statements, store)
for f in findings:
    print(f.code, f.line, f.template, f.closest, f.distance)

# Or check one statement at a time:
finding = check_statement(statements[0], store)
```

`Finding.code` is `"LT001"` (no match) or `"LT002"` (close match).
`Finding.closest` and `Finding.distance` are populated for LT002 findings
(the nearest stored template and the token-level edit distance to it),
and are `None` for LT001.
