# Usage

## Input formats

### JSONL (default)

One JSON object per line, matching the common OpenAI-style fine-tuning
shape:

```json
{"messages": [{"role": "system", "content": "..."}, {"role": "user", "content": "..."}, {"role": "assistant", "content": "..."}]}
```

`finetuneleak` extracts every string `content` value from every message
on every line and scans that extracted text. It does not scan `role`
values, JSON punctuation, or any other structural part of the line.

```bash
finetuneleak training_data.jsonl
```

### CSV

For simpler, flat provider formats. Pass `--csv` and name the column that
holds the free-text you want scanned:

```bash
finetuneleak --csv --text-column response training_data.csv
```

Only the named column's values are scanned; other columns (IDs, labels,
timestamps, etc.) are ignored.

## Flags

- `--csv` -- treat the input as CSV instead of JSONL.
- `--text-column NAME` -- the CSV column to scan (required with `--csv`).
- `--json` -- emit findings as a JSON array instead of human-readable text.
- `--strict` -- also exit `1` when only FL002 warnings are found (by
  default, FL002-only results exit `0`).

## Output

### Human-readable (default)

```
FL001 line 3 [messages[2].content]: <credit_card redacted, ends '1111'>
FL002 line 5 [messages[1].content]: <email redacted, ends '.com'>
```

Each line shows: finding code, the 1-based line number in the source
file, the field the value was found in, and a redacted preview. The full
matched value is never printed.

### JSON (`--json`)

```json
[
  {
    "code": "FL001",
    "kind": "credit_card",
    "severity": "blocker",
    "line": 3,
    "field": "messages[2].content",
    "redacted": "<credit_card redacted, ends '1111'>"
  }
]
```

Same redaction policy applies -- the `redacted` field never contains the
full matched value.

## Exit codes

- `0` -- clean, or only warnings (FL002) without `--strict`
- `1` -- at least one blocker (FL001), or a warning with `--strict`
- `2` -- usage error: file not found, invalid JSON on a line, missing
  `messages` key, or missing CSV column

## CI usage

Fail a CI job when fine-tuning data contains a likely secret, without
failing on lower-confidence warnings:

```bash
finetuneleak training_data.jsonl || exit 1
```

Or be strict and treat warnings as failures too:

```bash
finetuneleak --strict training_data.jsonl
```
