# logtemplatedrift

Statically cross-references **log statements in your source code** against
an **exported log-template store** (the kind of thing an AIOps
log-anomaly-detection pipeline, e.g. one built on
[Drain3](https://github.com/logpai/Drain3), uses to recognize "known" log
lines) and flags log lines whose current wording no longer matches anything
the pipeline recognizes.

Zero runtime dependencies, pure `ast`-based static analysis. Never executes
your code.

## Why

AIOps log-anomaly detectors mine a store of log "templates" -- e.g. the
line `User 12345 logged in from 10.0.0.1` gets abstracted to
`User <*> logged in from <*>` -- and flag any incoming log line that
doesn't match a known template as novel/anomalous. This creates a silent
maintenance trap: rename a variable in a log message, reword it slightly,
or add a new log statement, and:

- the template store is now stale, so the detector starts firing
  false-positive "novel pattern" alerts on completely normal log lines, **or**
- worse, if the pipeline auto-learns new templates without alerting anyone,
  monitoring coverage silently changes and nobody notices.

Nothing catches this at review time today. Drain3 itself is a **runtime
template-mining library** -- it builds and updates templates from a live
log stream, it does not statically compare your source code against an
exported template store. `logtemplatedrift` does that specific
cross-reference, so drift is caught in a PR/CI diff instead of via a flood
of false alerts (or silent coverage loss) in production. See
[DETAILS.md](DETAILS.md) for the full, honest comparison against Drain3.

## Install

```bash
pip install logtemplatedrift
```

## Usage

```bash
logtemplatedrift src/ --template-store templates.json
logtemplatedrift mymodule.py --template-store drain3_state.json --json
logtemplatedrift src/ --template-store templates.json --strict
```

Exit codes: `0` clean (or only close-match warnings, unless `--strict`),
`1` a blocking finding (or `--strict` + any finding), `2` usage/syntax
error.

## What it checks (v0.1)

1. **LT001 (blocker)** -- a log statement's derived template has no match
   anywhere in the template store: either a brand-new log line the
   pipeline has never captured, or one that drifted far enough from a
   previously-matching template to no longer resemble it.
2. **LT002 (warning)** -- a log statement's derived template is a
   close-but-not-exact match to a stored template (small token-level edit
   distance) -- likely a genuine small wording change rather than a
   brand-new log line. Fails the run only with `--strict`.

## Template store formats

- **Plain template list** (primary, robustly supported): `{"templates": [...]}` or a bare JSON/YAML array of template strings.
- **Drain3 native snapshot** (best-effort bonus support): Drain3's own
  jsonpickle-based persistence file. See [DETAILS.md](DETAILS.md) for
  exactly how much of that format is reliably parsed.

## Library usage

```python
from logtemplatedrift import extract_log_statements, load_template_store, check_statements

statements = extract_log_statements(open("mymodule.py").read())
store = load_template_store("templates.json")
findings = check_statements(statements, store)
for f in findings:
    print(f)
```

See [docs/USAGE.md](docs/USAGE.md) for more, and [DETAILS.md](DETAILS.md)
for the gap analysis, the templating heuristic's limits, and the
close-match heuristic's exact definition.

## License

MIT
