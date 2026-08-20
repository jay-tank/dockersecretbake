# Examples

- `drifted_example.py` -- a function whose docstring still documents a
  parameter (`card_token`) that was renamed (`currency`) in the real
  signature. Run `docparity examples/drifted_example.py` to see it flagged.
- `clean_example.py` -- the same idea kept in sync, plus a function with no
  params section at all (which docparity intentionally never flags).
