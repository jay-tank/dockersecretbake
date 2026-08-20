# Usage

## CLI

```bash
docparity <path> [<path> ...] [--stale-only]
```

- `<path>` -- one or more files or directories. Directories are scanned
  recursively for `*.py` files.
- `--stale-only` -- only print "stale" findings (documented parameters
  that no longer exist in the signature). Suppresses "missing
  documentation" findings, useful if you want a stricter/quieter signal
  in CI to start with.

Exit codes:

| Code | Meaning |
|------|---------|
| 0    | No findings |
| 1    | One or more findings printed |
| 2    | No Python files found, or a file failed to parse |

## Example

```
$ docparity examples/drifted_example.py
examples/drifted_example.py:4: charge_card(): docstring documents 'card_token' which is not a parameter
examples/drifted_example.py:4: charge_card(): parameter 'currency' is not documented
```

## CI integration

Add to a pre-commit hook or CI step:

```yaml
- name: Check docstring/signature drift
  run: docparity src/
```

A non-zero exit fails the step only when a documented parameter has
drifted from the real signature.

## Library API

```python
from docparity import scan_file, scan_source

# From a file on disk
findings = scan_file("mymodule.py")

# From a source string (e.g. in a pre-commit hook operating on staged content)
findings = scan_source(source_text, filename="mymodule.py")

for f in findings:
    print(f.file, f.line, f.function, f.kind, f.param)
```

`Finding.kind` is either `"stale"` (documented, not a real parameter) or
`"missing"` (real parameter, not documented).
