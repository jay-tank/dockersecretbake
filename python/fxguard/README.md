# fxguard

Catches currency decimal-place assumption bugs before they reach
production. Most currencies use 2 decimal places (dollars/cents), but ISO
4217 has exceptions: **JPY and KRW use 0 decimals**, **BHD, KWD, and OMR
use 3**. Code that hardcodes a `* 100` / `/ 100` cents conversion, or
formats an amount to exactly 2 decimal places, silently produces a 100x or
1000x error when the currency is one of these exceptions.

No dedicated static linter checks for this today — it's either enterprise
ERP internal validation (NetSuite/SAP) or advice blog posts, not an
external CI-gate tool.

## Quick start

```bash
pip install fxguard
fxguard check ./src
```

Zero runtime dependencies — the whole thing is built on Python's `ast`
module.

## Example

```python
def to_major_units(amount_minor, currency):
    if currency == "JPY":
        pass
    return amount_minor / 100  # bug: JPY has 0 decimal places, not 2
```

```
$ fxguard check example.py
example.py:3: FX001 hardcoded 2-decimal-place assumption used alongside non-2-decimal currency code(s) JPY in the same scope -- this silently corrupts amounts for these currencies.

fxguard: 1 finding(s).
```

Exit code is `1` when findings exist, `0` otherwise — safe to drop straight
into CI.

## Library API

```python
from fxguard import scan_source, scan_path

findings = scan_source(python_source_code_as_string, filename="example.py")
findings = scan_path("./my_project/")  # recursively scans .py files
```

## v0.1 scope

- One rule: **FX001** — a 2-decimal-assumption operation and a reference to
  a non-2-decimal currency code (JPY, KRW, BHD, KWD, OMR) appearing in the
  same function/module scope.
- Fires only when **both** signals are present in the same scope — a bare
  `* 100` with no currency-code signal nearby is never flagged, to keep
  false positives low.
- Not in scope yet: stale exchange-rate-timing checks (deferred to v0.2),
  a currency-decimals lookup-table completeness check, any live
  exchange-rate/network integration.

See [DETAILS.md](DETAILS.md) for the full design, and
[docs/USAGE.md](docs/USAGE.md) for the complete API/CLI reference.

## Examples

See [examples/](examples/) for a snippet with the bug and one handling it
correctly.

## License

MIT
