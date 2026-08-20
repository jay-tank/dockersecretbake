# fxguard — Usage Reference

## Installation

```bash
pip install fxguard
```

Zero runtime dependencies.

## CLI

```bash
fxguard check <path>              # human-readable output, exit 1 if any finding, 0 otherwise
fxguard check <path> --json       # JSON array output
```

`<path>` may be a single `.py` file or a directory, scanned recursively for
`.py` files.

Example JSON output:

```json
[
  {
    "file": "example.py",
    "line": 3,
    "code": "FX001",
    "message": "FX001: hardcoded 2-decimal-place assumption used alongside non-2-decimal currency code(s) JPY in the same scope -- this silently corrupts amounts for these currencies."
  }
]
```

## Library API

### `scan_source(source: str, filename: str = "<string>") -> list[Finding]`

Scans a Python source string and returns any `Finding`s.

### `scan_path(path: str) -> list[Finding]`

Scans a single file or recursively scans a directory of `.py` files.

### `Finding`

```python
@dataclass(frozen=True)
class Finding:
    file: str
    line: int
    code: str  # "FX001"
    message: str
```

## Rule reference

### FX001 — 2-decimal-place assumption with a non-2-decimal currency

Fires when, in the same function or module scope, there is **both**:

1. A 2-decimal-assumption operation: `* 100` / `/ 100`, `round(x, 2)`,
   `f"{x:.2f}"`, `"{:.2f}".format(x)`, or `"%.2f" % x`.
2. A string-literal reference to one of `JPY`, `KRW` (0 decimals) or `BHD`,
   `KWD`, `OMR` (3 decimals).

Both signals must be present in the same scope for the rule to fire — a
lone `* 100`/`/ 100` with no currency-code signal nearby is never flagged.
See [DETAILS.md](../DETAILS.md) for the full detection design.

## CI integration

```yaml
- name: Run fxguard
  run: |
    pip install fxguard
    fxguard check ./src
```
