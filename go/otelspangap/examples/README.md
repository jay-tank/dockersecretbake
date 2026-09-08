# Examples

Realistic fixtures that `otelspangap` has actually been run against while
building this package.

```sh
go build -o otelspangap .
./otelspangap check examples/uninstrumented_handler.go
./otelspangap check examples/instrumented_handler.go   # clean
./otelspangap check examples/uninstrumented_view.py
./otelspangap check examples/uninstrumented_route.js
```

- `uninstrumented_handler.go` — a `net/http` handler with no `tracer.Start(...)`
  anywhere in its body. Flagged: `OS001`.
- `instrumented_handler.go` — the same handler wrapped in a span, using the
  real OpenTelemetry Go SDK. It carries `//go:build ignore` and is not part
  of this module's build (this module has zero third-party dependencies) —
  it's a standalone fixture to run `otelspangap` against directly. Clean.
- `uninstrumented_view.py` — a Flask view with no
  `tracer.start_as_current_span(...)`/`tracer.start_span(...)`. Flagged: `OS001`.
- `uninstrumented_route.js` — an Express route with no
  `tracer.startSpan(...)`/`startActiveSpan(...)`. Flagged: `OS001`.
