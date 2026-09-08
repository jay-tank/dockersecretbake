# Usage

```sh
otelspangap check <file-or-dir> [--json] [--strict]
```

## Checking a single file

```sh
otelspangap check handlers/orders.go
otelspangap check app/views.py
otelspangap check routes/orders.js
```

## Checking a whole tree

```sh
otelspangap check .
```

`otelspangap` walks the directory recursively, analyzing every recognized
`.go`, `.py`, `.js`, and `.ts` file. It skips `_test.go`, `*.test.js`/
`*.spec.js`/`*.test.ts`/`*.spec.ts`, `test_*.py`/`*_test.py`, and the
directories `.git`, `node_modules`, `vendor`, `.venv`/`venv`,
`__pycache__`, `dist`, and `build`.

## JSON output for CI

```sh
otelspangap check . --json
```

```json
[
  {
    "code": "OS001",
    "severity": "blocker",
    "message": "function \"GetOrder\" looks like an HTTP handler (net/http-style handler(w http.ResponseWriter, r *http.Request)) but has no tracer.Start(...) call anywhere in its body",
    "file": "handlers/orders.go",
    "line": 12,
    "object": "func GetOrder"
  }
]
```

## Failing CI on warnings too

`OS002` (a function whose parameter looks like a message/event payload,
with no span) is a warning by default — printed, but exit code `0`. Pass
`--strict` to also fail on it:

```sh
otelspangap check . --strict
```

## Suppressing a finding

Inline, on the entrypoint's own source line:

```go
func Healthz(w http.ResponseWriter, r *http.Request) { // otelspangap:ignore
```

```python
@app.route("/healthz")
def healthz():  # otelspangap:ignore
    return "ok"
```

```js
app.get('/healthz', (req, res) => res.send('ok')); // otelspangap:ignore
```

Or via a `.otelspangapignore` file placed next to the file/directory you
scan (looked up as `<scanned-dir-or-file's-dir>/.otelspangapignore`):

```
# .otelspangapignore
# path:line — line is the entrypoint's own line (func/def/route-call line)
handlers/healthz.go:8
app/views.py:22
```

## Exit codes

| Code | Meaning |
| ---- | ------- |
| `0`  | No findings, or only `OS002` warnings without `--strict`. |
| `1`  | At least one `OS001` blocker (or an `OS002` warning with `--strict`). |
| `2`  | Usage error: bad path, no recognized source files found, or an I/O error. |

## Example CI step

```yaml
- name: Check for uninstrumented entrypoints
  run: |
    go install github.com/jay-tank/otelspangap@latest
    otelspangap check .
```

## What's flagged and what isn't

See [`../DETAILS.md`](../DETAILS.md) for the full detection design per
language and named limitations — most importantly, that a thin handler
that calls another, already-instrumented function is a real, undetected
false positive in v0.1 (no call-graph resolution).
