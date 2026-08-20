# Examples

- `unsafe_example.py` — a JPY amount run through a `/100` cents conversion.
  `fxguard check unsafe_example.py` reports an FX001 finding and exits 1.
- `safe_example.py` — JPY handled without a `/100` division, and USD
  handled correctly with `/100`. `fxguard check safe_example.py` reports no
  findings and exits 0.
