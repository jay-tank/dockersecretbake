# Examples

Fixture files used by the integration tests (`tests/test_cli.py`), each
demonstrating one detection scenario:

- `rr001_django_no_lag_handling.py` -- genuine RR001: a Django `.create()` on
  the default (primary) manager immediately followed by a `.using("replica")`
  read of the same model, with no lag-handling call in between.
- `clean_wait_for_replica.py` -- two clean variants: a `wait_for_replica()`
  call between the write and the read, and a read explicitly re-routed to
  `.using("default")` (the primary) instead of the replica.
- `rr002_low_confidence_match.py` -- RR002: a write/read pair on
  primary/replica-named raw connection variables where the same-target match
  can't be confirmed from a literal table name.
- `clean_unrelated_models.py` -- a write and a replica read on two genuinely
  different models in the same function; must never be flagged.
