# Examples

All examples are checked against `template_store.json`, which contains
three templates:

- `User <*> logged in from <*>`
- `Shutting down gracefully`
- `Payment of <*> processed for order <*>`

Fixtures:

- `clean_example.py` -- every log statement matches a stored template
  exactly. `logtemplatedrift examples/clean_example.py --template-store
  examples/template_store.json` exits `0` with no findings.
- `drifted_example.py` -- one log statement whose wording changed enough to
  no longer resemble the stored login template, and one brand-new log
  statement never captured by the store. Both are reported as `LT001` and
  the run exits `1`.
- `close_drift_example.py` -- a log statement with a single small wording
  change ("logged in" -> "authenticated") close to a stored template.
  Reported as `LT002` (warning); exits `0` normally, `1` with `--strict`.

Try them:

```bash
logtemplatedrift examples/clean_example.py --template-store examples/template_store.json
logtemplatedrift examples/drifted_example.py --template-store examples/template_store.json
logtemplatedrift examples/close_drift_example.py --template-store examples/template_store.json
logtemplatedrift examples/close_drift_example.py --template-store examples/template_store.json --strict
```
