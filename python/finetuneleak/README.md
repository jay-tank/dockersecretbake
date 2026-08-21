# finetuneleak

Scan LLM fine-tuning dataset files (JSONL or CSV) for PII- and
secret-looking values **before** you submit them to a fine-tuning job.

Fine-tuning data is a different, more severe leak vector than a runtime
prompt leaking PII once: it gets baked permanently into the model's
weights, is much harder to "undo" (often requiring a full retrain), and
fine-tuned models have been shown in research to memorize and regurgitate
verbatim training examples. A single SSN or API key sitting in a
fine-tuning file is a much stickier problem than one leaked log line.

`finetuneleak` extracts the actual text content out of your dataset
format (it does not scan raw file bytes or JSON structural syntax) and
checks it for:

- SSN-shaped digit patterns
- Credit-card-shaped digit sequences, validated with a Luhn checksum
- API-key-shaped strings (`sk-`, `AKIA`, `ghp_`, `xox[bp]-` prefixes, plus
  a generic high-entropy-string catch-all)
- Email addresses

See [DETAILS.md](DETAILS.md) for the full detection design, false
positive/negative limits, and how this differs from generic PII scanners.
See [docs/USAGE.md](docs/USAGE.md) for the full CLI reference.

## Install

```bash
pip install finetuneleak
```

## Quick start

```bash
# OpenAI-style fine-tuning JSONL: {"messages": [{"role": ..., "content": "..."}]}
finetuneleak training_data.jsonl

# Simpler flat CSV format
finetuneleak --csv --text-column response training_data.csv

# Machine-readable output
finetuneleak --json training_data.jsonl

# Also fail (non-zero exit) on lower-confidence warnings
finetuneleak --strict training_data.jsonl
```

## Findings

| Code  | Severity | Meaning |
|-------|----------|---------|
| FL001 | blocker  | Luhn-valid credit-card-shaped number or recognizable-prefix API key |
| FL002 | warning  | SSN-shaped digit pattern, email address, or generic high-entropy token |

## Exit codes

- `0` -- clean (or only FL002 warnings, without `--strict`)
- `1` -- FL001 blocker present, or FL002 present with `--strict`
- `2` -- usage error (file not found, unparseable JSONL/CSV)

## Redaction

`finetuneleak` never prints a full matched secret value to stdout, stderr,
or JSON output -- only the pattern type and the last few characters, e.g.
`<api_key redacted, ends 'wxyz'>`. Verified in
[`tests/test_integration.py`](tests/test_integration.py).

## License

MIT, see [LICENSE](LICENSE).
