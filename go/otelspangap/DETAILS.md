# otelspangap — Design Details

## Why this exists

OpenTelemetry auto-instrumentation exists per framework
(`opentelemetry-instrumentation-flask`, `opentelemetry-instrumentation-express`,
the Go auto-instrumentation eBPF agent, and similar) — but it only wraps
entrypoints the instrumentation library already knows the shape of, and only
when a team has actually wired it in. It says nothing about:

- a handler in a codebase that isn't running auto-instrumentation at all
  (manual/SDK-only tracing, a partial rollout, a service migrated off
  auto-instrumentation for performance reasons);
- a custom internal function or background job/consumer callback that no
  framework-specific auto-instrumentation package reaches in the first
  place;
- catching the gap **before code ships**, as a CI gate, rather than
  discovering it after the fact by noticing a request never produced a
  trace in production.

The result: it is entirely possible to add a new HTTP handler, message
consumer, or scheduled job with zero span creation anywhere in it, ship it,
and have nothing in source review or CI flag that this code path is
invisible in traces — until someone goes looking for it in a
trace-exploration tool and it simply isn't there.

## What's already searched for and confirmed not to exist

Two searches were run before building this package:

1. "static analyzer missing opentelemetry instrumentation coverage CLI" —
   surfaced OpenTelemetry Weaver (a semantic-conventions CLI that can
   measure whether your *tests* exercise your *already-instrumented* code —
   a test-coverage-of-instrumentation tool, not a source scanner for
   entrypoints with zero instrumentation), the `opentelemetry-instrument`
   zero-code auto-instrumentation CLI (runtime auto-wrapping of known
   libraries, not a static gap analyzer), and generic auto-instrumentation
   troubleshooting docs. None of these look at source code to find
   entrypoints that were never wired up in the first place.
2. "otel span coverage linter" — surfaced `go-spancheck` (a golangci-lint
   analyzer that checks spans that already exist for missing `.End()`/
   `.SetStatus()`/`.RecordError()` calls — it operates on a span you already
   created, not on finding entrypoints with **no** span at all) and
   `spaniel` (computes span coverage **from an already-recorded trace
   stream** — i.e., post-hoc, at runtime, on data you already have; it needs
   your service to be running and emitting traces to tell you what's
   missing, which is the same fundamental approach as this workspace's
   `spanhawk`, not a source-level pre-ship gate).

Neither search turned up a static, source-level tool that scans handler/
consumer/job source code for missing OpenTelemetry span creation before the
code ships. This is a genuine, confirmed gap — the closest tools operate
either at the auto-instrumentation-runtime layer (they wrap what they
recognize, they don't audit what's missing) or at the post-hoc
trace-analysis layer (they need traces to already exist). `otelspangap`
sits in the gap between those two: a static, pre-ship, zero-runtime-data
coverage check.

## Non-overlap with `spanhawk` (this workspace)

`spanhawk` analyzes an **already-recorded TRACE file** for critical-path/
self-time attribution — it needs traces that already exist, and its unit of
analysis is a captured trace. `otelspangap` never touches a trace: it reads
**source code** and flags entrypoints with **zero span-creation calls
anywhere in their body**, checked before the code ships. One is a
post-hoc performance/critical-path analyzer over recorded data; the other is
a pre-ship coverage gate over source. They answer different questions
("where did time go in this trace I captured" vs. "which of my entrypoints
never create a span at all") and neither can substitute for the other.

## v0.1 scope, per language

### Go

Real `go/ast`/`go/parser` analysis (idiomatic since `otelspangap` is itself
a Go tool). A file's top-level `FuncDecl`s are inspected; a function is
treated as an HTTP handler entrypoint if its signature matches one of:

- `func(w http.ResponseWriter, r *http.Request)` — stdlib `net/http`,
  `chi`, and `gorilla/mux` all use this exact shape for `HandleFunc`-style
  registration;
- `func(c *gin.Context)` — gin;
- `func(c echo.Context) error` — echo (the return type isn't checked, only
  the single `echo.Context` parameter, since echo handlers always return
  `error` and checking it adds nothing).

For a matched handler, its body's source text (from `{` to `}`, taken
directly from the original file bytes by AST position, not re-serialized)
is searched for the literal substring `tracer.Start(`. No match → `OS001`
(blocker).

A function that does **not** match a handler shape, but has at least one
parameter literally named `msg`, `message`, or `event` (case-insensitive),
is treated as a possible message/event-consumer callback — a much weaker,
heuristic signal, since there is no structural way to recognize "this is a
Kafka/SQS/RabbitMQ consumer callback" the way `RegisterXServer` names a
gRPC registration. No `tracer.Start(` in its body → `OS002` (warning, not
blocker — a plain helper function that happens to take a parameter named
`event` is a plausible false positive, which is why this is opt-in via
`--strict` rather than a default failure).

**Router-registration call sites are not tracked.** v0.1 recognizes a
handler purely by its function signature shape, not by confirming it was
actually passed to `router.GET(...)`/`mux.HandleFunc(...)`/etc. This means
a function that happens to have a handler-shaped signature but is never
actually registered as a route will still be flagged — a real, named
false-positive class, traded off against the complexity of resolving every
router's registration API (net/http, chi, gorilla/mux, gin, and echo each
register routes differently, and resolving all of them robaustly is
significant added complexity for v0.1).

### Python

Regex/indentation-based scanning, not a full Python parser (deliberately —
pulling in a third-party Python-grammar parser as a Go dependency for this
scope isn't worth it, and this workspace's convention for non-Go source
scanning in a Go tool is a heuristic pass, same as documented for other
packages in this catalog).

A function is treated as a view entrypoint when either:

- it is immediately preceded (allowing stacked decorators) by a decorator
  matching `@<name>.route(`/`@<name>.get(`/`post(`/`put(`/`delete(`/`patch(`
  — covering Flask (`@app.route`) and FastAPI (`@app.get`, `@router.post`,
  etc.) route decorators; or
- it is a Django class-based view HTTP method: `def get(self, request...)`
  / `post`/`put`/`delete`/`patch`/`head`, matched structurally by name and
  the `self, request` parameter shape, without needing to confirm the
  enclosing class actually subclasses `View`.

The function's body is taken as every subsequent line indented strictly
more than the `def` line, up to (not including) the first line at or below
that indentation. That body text is searched for the literal substrings
`start_as_current_span(` and `start_span(` (matching both
`tracer.start_as_current_span(...)` and `tracer.start_span(...)`, and
`with tracer.start_as_current_span(...):`). No match → `OS001` (blocker).

**Indentation-based body extraction is line-textual, not a real Python
tokenizer.** A body containing a triple-quoted string or comment whose text
happens to contain a line at a lower indentation than the `def` will
truncate the detected body early — a named, accepted limitation for a
regex-based scan.

### Node/TypeScript

Also regex/brace-matching, not a real JS/TS parser. A route registration is
recognized by the pattern `<anything>.get(`/`post(`/`put(`/`delete(`/
`patch(` — deliberately not constrained to a specific receiver name
(`app`/`router`/`fastify`/`api`/...), since these are just local variable
names bound to an Express `Router()`/Fastify instance and enumerating every
possible name a codebase might use is not tractable structurally. This is
the loosest of the three language heuristics and is the one most likely to
produce an unrelated false positive (e.g., a non-HTTP object that happens
to have a `.post(...)` method) — named here rather than left implicit.

Once a registration call is found, `otelspangap` scans forward (a short,
bounded lookahead) for the first `{` after the match — the opening brace of
the handler function/arrow literal passed as (usually the last) argument —
then extracts everything up to the matching `}` by counting brace depth.
That extracted body text is searched for the literal substrings
`startSpan(` and `startActiveSpan(`. No match → `OS001` (blocker).

**A handler passed by name/reference — `app.get('/x', myHandler)` — is not
resolved to `myHandler`'s definition.** v0.1 only inspects an inline
function/arrow literal passed directly as the route argument; a named
function reference is not followed to its declaration (anywhere in the
file or another file), so a route wired to a named, already-instrumented
handler will not be found and analyzed at all — silently skipped rather
than incorrectly flagged, but a real coverage gap in the detector itself,
named here honestly.

## Explicitly out of scope for v0.1 (all languages)

- **No call-graph resolution.** A thin handler that does nothing but call
  another function one level down that *does* create a span — e.g.
  `func GetOrder(w, r) { doGetOrder(w, r) }` where `doGetOrder` has the
  `tracer.Start(...)` call — is a genuine false positive in v0.1.
  `otelspangap` only ever looks inside the entrypoint function's own body
  text; it does not resolve calls to other functions, in the same file or
  otherwise, to see if a span is created further down the call stack. This
  is the single most consequential limitation of this tool and is stated
  here plainly rather than glossed over: a codebase that consistently wraps
  handlers thinly and delegates to an inner, instrumented function will see
  `otelspangap` flag every one of those handlers.
- **No confirmation that a recognized handler shape is actually registered
  as a route** (Go) — see above.
- **No cross-file resolution** for a named handler reference (Node) or an
  interceptor/decorator defined in another module (any language).
- **No recognition of gRPC service methods or cron/scheduler entrypoints in
  v0.1**, despite being named in the original concept for this package — the
  three shapes actually implemented (HTTP handlers, a lightweight
  message-consumer heuristic, and Django/Flask/FastAPI views) are the ones
  with a genuinely recognizable, low-false-positive structural signature.
  gRPC service methods (recognizing a `.proto`-generated
  `type XServer interface` method implementation structurally, without
  false-flagging every regular struct method with a `context.Context` first
  parameter) and cron/scheduler entrypoints (there is no single, common
  registration API across `robfig/cron`, Kubernetes CronJobs, systemd
  timers, and language-native schedulers) do not have a similarly tight,
  low-noise structural pattern, and adding a weak heuristic for either would
  either miss most real cases or produce enough false positives to make the
  tool unusable as a CI gate. This is a deliberate v0.1 scope-narrowing,
  named here rather than silently dropped.
- **No distinction between a legitimate reason a handler has no span**
  (e.g. it's a trivial static-file/healthcheck handler someone has decided
  isn't worth tracing) **and an accidental gap** — that's exactly what the
  ignore mechanism (inline comment or `.otelspangapignore`) is for; a team
  is expected to actively suppress the ones they've reviewed and decided
  are fine.

## Findings

- **OS001** (blocker) — an HTTP handler (Go: net/http/gin/echo shape;
  Python: Flask/FastAPI/Django view; Node: Express/Fastify route) has no
  recognized span-creation call anywhere in its body.
- **OS002** (warning; blocker with `--strict`) — Go only: a function with a
  parameter named `msg`/`message`/`event` (a weak signal for a
  message-consumer callback) has no `tracer.Start(` call in its body.

## Architecture

- **`collect.go`** — `CollectFiles` (single file or recursive directory
  walk, classifying each file's language by extension and skipping test
  files and common vendor/build directories).
- **`ignore.go`** — `.otelspangapignore` loading (`file:line` pairs) and
  `HasInlineIgnore` (the `otelspangap:ignore` inline-comment marker, which
  is language-agnostic — it's recognized as a plain substring regardless of
  whether it's preceded by `//`, `#`, or any other comment syntax).
- **`go_check.go`** — `CheckGoFile`: the `go/ast`-based Go handler/consumer
  scan (OS001, OS002).
- **`python_check.go`** — `CheckPythonFile`: the decorator/indentation-based
  Flask/FastAPI/Django view scan (OS001).
- **`node_check.go`** — `CheckNodeFile`: the route-registration/brace-match
  Express/Fastify scan (OS001).
- **`report.go`** — deterministic sorting plus `RenderText`/`RenderJSON`.
- **`main.go`** — the `otelspangap check <path> [--json] [--strict]` CLI
  entry point and exit-code policy.

## Testing

- **Unit tests** (`go_check_test.go`, `python_check_test.go`,
  `node_check_test.go`, `collect_test.go`, `ignore_test.go`,
  `report_test.go`) cover: OS001 detection for net/http and gin handlers in
  Go, OS002 for a message-shaped parameter, a plain non-handler function
  producing no findings, inline-ignore and `.otelspangapignore`
  suppression, Flask/FastAPI/Django OS001 detection and the clean
  (instrumented) case in Python, Express and Fastify OS001 detection and
  the clean case in Node, file collection for both a single file and a
  directory, ignore-file parsing, and JSON/text rendering with
  deterministic sort order.
- **Integration tests** (`main_test.go`, `TestIntegration_RealBinary`)
  build the real `otelspangap` binary with `go build` and run it as a
  subprocess against the fixtures in `testdata/`, asserting on actual
  process exit codes and stdout/stderr for Go, Python, and Node fixtures,
  `--json`, `--strict`, and usage/missing-file errors.
- Fixtures in `testdata/`: `os001-http-handler.go` / `clean-http-handler.go`
  / `os001-gin-handler.go` (Go HTTP handlers), `os002-consumer-warning.go`
  (Go message-consumer heuristic), `not-a-handler.go` (a plain function,
  confirming no false positive), `ignored-inline.go` (inline-ignore
  suppression), `os001-view.py` / `clean-view.py` / `os001-fastapi.py` /
  `os001-django-view.py` (Python views), and `os001-express.js` /
  `clean-express.js` / `os001-fastify.ts` (Node/TS routes).

## Package identity

- **Name:** `otelspangap`.
- **Ecosystem:** Go (module + CLI), scanning Go/Python/Node source.
- **License:** MIT.
- **Local path:** `packages/go/otelspangap/`.
