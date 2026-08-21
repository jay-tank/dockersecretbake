# Usage

## Install

```bash
pip install asyncleak
```

or, for local development:

```bash
pip install -e ".[dev]"
```

## Basic scan

```bash
asyncleak path/to/file.py
asyncleak path/to/package/          # recurses through *.py files
asyncleak src/ tests/               # multiple paths
```

Output (text, default):

```
src/app.py:42:5: AL001 [blocker] return value is discarded (bare expression statement) -- the Task may be garbage collected before it completes
src/app.py:58:9: AL002 [warning] assigned to a variable that is never referenced again in this function body -- the Task may be garbage collected before it completes

asyncleak: 1 blocker(s), 1 warning(s) in 2 file(s)
```

## JSON output

```bash
asyncleak --json src/
```

```json
[
  {
    "code": "AL001",
    "severity": "blocker",
    "filename": "src/app.py",
    "line": 42,
    "col": 5,
    "message": "return value is discarded (bare expression statement) -- the Task may be garbage collected before it completes",
    "function": "handle_request"
  }
]
```

## Exit codes

| Code | Meaning |
|------|---------|
| `0`  | Clean (no AL001; no AL002 unless `--strict`) |
| `1`  | AL001 blocker(s) present, or AL002 present with `--strict` |
| `2`  | Usage error: no Python files found under the given paths, or a file failed to parse (syntax error) |

## `--strict`

By default, AL002 (the "assigned but unused" near-miss) is reported but
does not affect the exit code, since it can be a false positive when the
variable is genuinely used elsewhere in ways asyncleak can't see (see
`DETAILS.md`). Pass `--strict` to also fail the run (exit `1`) when AL002
findings are present:

```bash
asyncleak --strict src/
```

## CI integration

```yaml
- name: Check for fire-and-forget asyncio tasks
  run: |
    pip install asyncleak
    asyncleak src/
```

Add `--strict` once your codebase's AL002 findings are cleaned up, to
prevent new near-misses from being introduced.
