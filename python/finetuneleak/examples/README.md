# Examples

- `clean.jsonl` / `clean.csv` -- no PII or secret-shaped values; `finetuneleak` exits `0`.
- `leaky.jsonl` / `leaky.csv` -- contains intentionally planted, non-sensitive test values:
  - `4111111111111111` is the well-known **public** Luhn-valid Visa test card number
    used industry-wide for testing (never a real card number).
  - `sk-abcdefghijklmnopqrstuvwx1234` is a fabricated, non-functional API-key-shaped string.
  - `123-45-6789` is a commonly used fictional/example SSN pattern.
  - `jane.doe@example.com` uses the reserved `example.com` domain.

Try it:

```bash
finetuneleak examples/clean.jsonl        # exit 0, no output
finetuneleak examples/leaky.jsonl        # exit 1, FL001 findings printed (redacted)
finetuneleak --csv --text-column text examples/leaky.csv
```
