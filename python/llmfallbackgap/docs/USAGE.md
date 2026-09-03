# Usage

## CLI

```bash
llmfallbackgap <path> [<path> ...] [--json] [--strict]
```

- `<path>` -- one or more files or directories. Directories are scanned
  recursively for `*.py` files (`.git`, `__pycache__`, `.venv`, `venv`,
  `node_modules`, `build`, `dist`, `.tox` are skipped).
- `--json` -- emit findings as a JSON array instead of human-readable text.
- `--strict` -- also exit `1` when only `LF002` (warning) findings are
  present. Without `--strict`, `LF002` alone still exits `0` so teams can
  adopt the tool gradually, starting with the LF001 blocker only.

Exit codes:

| Code | Meaning |
|------|---------|
| 0    | No blocker findings (and no warnings under `--strict`) |
| 1    | An LF001 blocker was found (or any finding, under `--strict`) |
| 2    | No Python files found, or a file failed to parse |

## Example

```
$ llmfallbackgap examples/bare_no_fallback.py
examples/bare_no_fallback.py:8:16: [BLOCKER LF001] an LLM .chat.completions.create(...) call has no try/except around it and is not routed through a litellm Router with fallbacks= -- a primary provider failure has zero fallback and propagates unhandled.
  fix: Add a cross-provider fallback: wrap the call in try/except and call a DIFFERENT provider or model in the except block (e.g. primary=Anthropic, fallback=OpenAI), or route the call through litellm's Router with fallbacks=[...] configured. A same-provider retry does not help during a provider-wide outage or rate-limit event.
```

## Suppressing a finding

```python
response = client.chat.completions.create(  # llmfallbackgap: ignore
    model="gpt-4o-mini",
    messages=messages,
)
```

A targeted `# noqa: LF001` or `# noqa: LF002` works too; a bare `# noqa`
silences any rule on that line.

## CI integration

```yaml
- name: LLM cross-provider fallback gate
  run: |
    pip install llmfallbackgap
    llmfallbackgap src/
```

## Library API

```python
from llmfallbackgap import scan_file, scan_source

# From a file on disk
findings = scan_file("mymodule.py")

# From a source string (e.g. in a pre-commit hook operating on staged content)
findings = scan_source(source_text, filename="mymodule.py")

for f in findings:
    print(f.file, f.line, f.col, f.rule, f.severity, f.message)
    print(f.to_dict())
```

`Finding.rule` is `"LF001"` (blocker, no fallback mechanism at all) or
`"LF002"` (warning, try/except present but no detectably different
provider/model call in the except block).
