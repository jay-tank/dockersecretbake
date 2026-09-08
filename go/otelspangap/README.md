# otelspangap

A static, zero-config CLI that flags request/task entrypoints — HTTP
handlers, message-consumer callbacks, cron-adjacent functions — that have
**no OpenTelemetry span creation anywhere in their body**:

- Go: no `tracer.Start(` call in an `http.HandlerFunc`-shaped, gin, or echo
  handler (`OS001`, blocker), or in a function whose parameter is named like
  a message payload (`msg`/`message`/`event`) (`OS002`, warning).
- Python: no `tracer.start_as_current_span(`/`tracer.start_span(` call in a
  Flask/FastAPI view (`@app.route`/`@app.get`/`@router.post`/...) or a
  Django class-based view HTTP method (`OS001`, blocker).
- Node/TS: no `tracer.startSpan(`/`startActiveSpan(` call in an
  Express/Fastify route handler (`OS001`, blocker).

Auto-instrumentation libraries (`opentelemetry-instrumentation-flask`, the
Node/Python/Go auto-instrumentation agents) wrap **known** framework
entrypoints for you at runtime — but they say nothing about which of your
handlers still lack a span if you aren't using them, and nothing about
custom internal functions or background/consumer jobs auto-instrumentation
never reaches in the first place. `otelspangap` is a source-level,
before-it-ships coverage gate for exactly that blind spot. See
[`DETAILS.md`](DETAILS.md) for the full gap analysis, scope, and named
limitations.

## Install

Build from source (this module has zero third-party dependencies):

```sh
CGO_ENABLED=0 go build -o otelspangap .
```

Or:

```sh
go install github.com/jay-tank/otelspangap@latest
```

## Usage

```sh
otelspangap check <file-or-dir> [--json] [--strict]
```

- `check <file-or-dir>` — analyze a single file, or every recognized
  `.go`/`.py`/`.js`/`.ts` file (recursively, skipping `_test.go`,
  `*.test.js`, `node_modules/`, `vendor/`, `.venv/`, etc.) under a
  directory.
- `--json` — emit findings as a JSON array instead of human-readable text.
- `--strict` — also exit non-zero when only warning-level (`OS002`)
  findings are present.

Exit codes: `0` clean (or warnings only, without `--strict`), `1` a blocker
finding (or a warning with `--strict`), `2` usage error.

### Suppressing a finding

Either add an inline comment on the entrypoint's line:

```go
func Healthz(w http.ResponseWriter, r *http.Request) { // otelspangap:ignore
```

```python
def healthz(request):  # otelspangap:ignore
```

or list `file:line` pairs in a `.otelspangapignore` file next to (or inside)
the path you scan:

```
# .otelspangapignore
handlers/healthz.go:12
```

See [`docs/USAGE.md`](docs/USAGE.md) for full examples and
[`examples/`](examples/) for runnable fixtures.

## Scope (v0.1)

This is a heuristic, single-function-body scan — real `go/ast` for Go
source, regex/indentation heuristics for Python and Node/TS. It does
**not** follow a thin wrapper handler down into an already-instrumented
function one level below it, and does not resolve imports across files.
Both are named, honest limitations in [`DETAILS.md`](DETAILS.md), not
overclaimed coverage.

## License

MIT — see [`LICENSE`](LICENSE).
