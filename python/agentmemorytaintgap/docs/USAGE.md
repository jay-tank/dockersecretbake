# Usage

## Install

```bash
pip install agentmemorytaintgap
```

Or, for local development, from the package directory:

```bash
pip install -e ".[dev]"
```

## Scanning

```bash
agentmemorytaintgap path/to/agent_code.py
agentmemorytaintgap path/to/agent_dir/
agentmemorytaintgap file_a.py file_b.py dir_c/
```

Multiple files and directories can be passed together; directories are
scanned recursively for `*.py` files.

## Flags

| Flag | Effect |
| :--- | :--- |
| `--json` | Emit a JSON payload (`findings`, `blockers`, `warnings`, `files_scanned`) instead of text. |
| `--strict` | Also exit `1` when only AT002 warnings are present (default: AT002 alone exits `0`). |

## Exit codes

| Code | Meaning |
| :--- | :--- |
| `0` | No AT001 blockers (and, without `--strict`, no AT002-only failure). |
| `1` | At least one AT001 blocker, or (with `--strict`) at least one AT002 warning. |
| `2` | Usage error: no Python files found, or a file failed to parse (syntax error). |

## Example: human-readable output

```
$ agentmemorytaintgap examples/unsafe_tool_output.py

BLOCKER  AT001 examples/unsafe_tool_output.py:6:4   Memory-write call stores content traced back to an untrusted origin (tool output / external fetch / raw user input) with no sanitization or provenance-tagging call in this function (agent memory poisoning risk).
        agent_memory.save_context({"input": user_query}, {"output": tool_result})
BLOCKER  AT001 examples/unsafe_tool_output.py:12:4   Memory-write call stores content traced back to an untrusted origin (tool output / external fetch / raw user input) with no sanitization or provenance-tagging call in this function (agent memory poisoning risk).
        memory_store.add(response.text)

1 file(s) scanned · 2 blocker(s) · 0 warning(s)
```

## Example: JSON output

```bash
agentmemorytaintgap examples/unsafe_tool_output.py --json
```

```json
{
  "findings": [
    {
      "rule": "AT001",
      "severity": "blocker",
      "path": "examples/unsafe_tool_output.py",
      "line": 6,
      "col": 4,
      "message": "Memory-write call stores content traced back to an untrusted origin (tool output / external fetch / raw user input) with no sanitization or provenance-tagging call in this function (agent memory poisoning risk).",
      "source_line": "    agent_memory.save_context({\"input\": user_query}, {\"output\": tool_result})"
    }
  ],
  "blockers": 2,
  "warnings": 0,
  "files_scanned": 1
}
```

## In CI

```yaml
- name: Install
  run: pip install agentmemorytaintgap
- name: Check agent memory writes
  run: agentmemorytaintgap agent/ --strict
```

## Running the test suite locally

```bash
pip install -e ".[dev]"
pytest tests/ -v
```
