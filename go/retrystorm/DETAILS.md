# DETAILS

## The problem

Retrying a failed call to a dependency is good practice — up to a point.
Retrying it the *wrong* way is one of the best-documented ways to turn a
partial, recoverable outage into a full cascading failure:

- AWS Builders' Library, "[Timeouts, retries, and backoff with
  jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)"
  — explains why retries with no backoff (or backoff with no jitter)
  synchronize clients into correlated retry spikes that can prevent a
  struggling dependency from ever recovering.
- Google SRE Book, ["Addressing Cascading
  Failures"](https://sre.google/sre-book/addressing-cascading-failures/) —
  documents retries-without-limits as a primary amplifier of cascading
  failure, alongside the recommendation to always cap retries and back off.

Both are essential reading. Neither is a piece of software you run against
your codebase.

## The gap (verified via web search, August 2026)

Searching for an existing static analyzer / linter / CLI that specifically
flags "a retry construct exists, but its backoff/jitter/cap configuration is
unsafe" turned up:

- **Retry *libraries*** that implement safe backoff+jitter correctly
  (`avast/retry-go`, `hashicorp/go-retryablehttp`, `sethvargo/go-retry`,
  Resilience4j, Polly, Tenacity, `retry-cli`) — these are the tools people
  reach for to configure retries, but none of them audit *other* code for
  misuse of themselves or of a hand-rolled retry loop.
- **Advice articles and blog posts** (the AWS/Google references above, and
  many derivative posts) that explain the failure mode in prose — but are
  not tooling, and don't run in CI.
- **General-purpose linters** (golangci-lint, staticcheck, ESLint, Semgrep,
  Bandit) that have no built-in rule for this pattern. Semgrep's public
  rule registry and golangci-lint's linter list were checked directly; no
  rule name or description matches "retry backoff" or "retry jitter" as of
  this writing.
- **The opposite-problem tools** that *do* exist and are well-known: linters
  and reviewers that flag **missing** retries around network calls (e.g. the
  workspace's own `retryless` concept, and various "flaky test / missing
  retry" tooling for LLM and HTTP calls). These solve the inverse problem —
  they want you to add a retry. retrystorm assumes a retry is already
  there and checks whether it's *safe*, which is a distinct, complementary
  concern: adding an unsafe retry (fixed-delay, no jitter, uncapped) can be
  worse for system reliability than having no retry at all, because it adds
  synchronized load to an already-struggling dependency.

No dedicated static CLI product targeting "retry present but dangerously
configured" as a standalone tool was found. That is the gap retrystorm
fills.

## What v0.1 checks

retrystorm is a **text/regex-based** scanner, not a type-checker or AST-based
analyzer. It recognizes a documented, fixed set of call shapes per
construct. This section is the exhaustive list — if your code doesn't match
one of these shapes, retrystorm will not see it (false negative), and it does
not attempt full data-flow or cross-function tracing.

### 1. `github.com/avast/retry-go` — `retry.Do(...)` / `retry.DoWithData(...)`

Anchor: `retry\.(Do|DoWithData)\(`. retrystorm extracts the full balanced
parenthesized call (which may span many lines) and inspects it for:

- `retry.DelayType(retry.BackoffDelay)` — presence means real exponential
  growth. retry-go's own **default** `DelayType` is `FixedDelay`, so a call
  with *no* `DelayType(...)` option at all has no backoff — **RS001**.
- `retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)` — jitter check.
  If `DelayType(retry.BackoffDelay)` is present but not combined with
  `RandomDelay` via `CombineDelay`, that's exact exponential backoff with no
  jitter — **RS002**.
- `retry.Attempts(N)` — cap check. retry-go's own default is `Attempts(10)`,
  a finite, sane cap, so a call with no `Attempts(...)` at all is **not**
  flagged (the library default is safe). `retry.Attempts(0)` means
  *unlimited* retries in retry-go — flagged as **RS003** (warning, since an
  explicit `0` is an unusual and probably deliberate choice, but still worth
  a human's attention).

### 2. `github.com/hashicorp/go-retryablehttp` — `retryablehttp.NewClient()` / `retryablehttp.Client{}`

Two shapes are recognized:

- `x := retryablehttp.NewClient()` followed (within a bounded lookahead
  window of source text after the call, documented below) by
  `x.RetryWaitMin = ...`, `x.RetryWaitMax = ...`, `x.RetryMax = ...`
  assignments on the same variable name.
- A composite literal: `retryablehttp.Client{RetryWaitMin: ..., RetryWaitMax:
  ..., RetryMax: ...}`.

Rules:

- If both `RetryWaitMin` and `RetryWaitMax` are set to the **same** literal
  expression, every retry waits the same fixed duration — **RS001**. If only
  one (or neither) is set, retrystorm assumes the library's own default
  range (`RetryWaitMin=1s`..`RetryWaitMax=30s`) applies, which does grow, so
  no RS001.
- **RS002 is intentionally not checked for this construct.**
  go-retryablehttp's built-in `DefaultBackoff` function does not add jitter
  regardless of `RetryWaitMin`/`RetryWaitMax` — jitter can only be added via
  a custom `Backoff` function field, and a text scanner cannot reliably
  verify what a user-supplied function does. Flagging every retryablehttp
  client for "no jitter" would be a near-100%-false-positive rule against
  code that's simply using the library as documented; retrystorm chooses to
  say nothing here rather than cry wolf. This is a documented gap, not an
  oversight.
- `RetryMax` set to `0` or negative is treated as **RS003** (unbounded).
  `RetryMax` missing entirely falls back to the library's own default of
  `4`, a finite, sane cap — not flagged.

**Known limitation:** the "lookahead window" after `NewClient()` is a fixed
number of characters of subsequent source text (2000 by default), not real
data-flow analysis. A client variable reassigned far from its construction,
passed through multiple functions before its fields are set, or aliased
under a different name will not be traced. A bare `return
retryablehttp.NewClient()` with no local variable assignment is also not
matched by the field-lookahead shape (there is no variable name to follow) —
only the un-configured, safe-defaults case is implicitly covered by "no
finding" in that scenario, which happens to be correct.

### 3. Hand-rolled retry loop

Anchor: `for i := 0; i < N; i++ { ... }` (a canonical bounded counting loop).
Inside the loop body, retrystorm looks for `time.Sleep(...)` calls. If every
`time.Sleep` argument in the loop is the **exact same source text**, and that
text does not reference the loop variable, the wait is a fixed duration every
attempt with zero growth — **RS001**.

If the sleep argument *does* reference the loop variable (e.g.
`time.Sleep(time.Duration(i+1) * base)`), retrystorm assumes growth is
present and does not flag it, and does not attempt to further validate
whether that growth is exponential vs. linear, or whether jitter is applied
— that finer-grained judgment is out of scope for a hand-rolled loop with no
named library to anchor semantics to. **RS003 does not apply** to this
construct: the loop bound `N` is itself an explicit, visible cap by
definition.

**Known limitation:** only the specific `for i := 0; i < N; i++` shape is
recognized (a `while`-style loop, a loop with a differently-named or
non-zero-initialized counter in an unusual position, or a retry expressed via
recursion, is not matched). This is deliberately narrow to keep the false
positive rate low.

### 4. gRPC-Go retry policy (service config JSON)

Anchor: `"retryPolicy": { ... }` (as found in gRPC service config, whether
embedded as a Go string literal or a standalone `.json` file). Within the
balanced JSON object:

- `"BackoffMultiplier": <n>` — if `n <= 1.0` (or the field is missing),
  the wait never grows — **RS001**.
- **RS002 is intentionally not checked.** The gRPC retry policy spec
  ([gRFC A6](https://github.com/grpc/proposal/blob/master/A6-client-retries.md))
  has no jitter field to misconfigure in the first place — randomization
  within the backoff window is mandated by the spec and implemented inside
  gRPC's own retry logic, not something the service config can turn off.
  There's nothing for retrystorm to check here.
- `"MaxAttempts": <n>` — if `n > 0`, treated as capped. If missing, this is
  flagged as **RS003** (warning): unlike retry-go or go-retryablehttp, the
  gRPC service config spec has no library-side default to fall back on for a
  retry policy block that's present but incomplete — a missing `MaxAttempts`
  on an otherwise-configured retry policy is unusual enough to be worth a
  human's attention.

## Severity and exit codes

- **RS001 / RS002 are blockers** (exit `1`): both represent zero-ambiguity
  configurations that will actively cause a retry storm (a fixed delay is a
  fixed delay; exponential backoff without jitter still synchronizes retries
  even though it looks safer). High confidence, high signal.
- **RS003 is a warning** (exit `0` unless `--strict`): a missing explicit cap
  in a call site retrystorm can see doesn't necessarily mean there's no cap
  at all — it may come from a different code path, a wrapper, or (as
  documented above) a library's own safe default that retrystorm already
  accounts for. Where a library default is known and safe, retrystorm
  doesn't warn at all; RS003 only fires when there's no safe default to fall
  back on, or an explicit value that means "unlimited." Because this is
  still a lower-confidence signal than RS001/RS002, it's a warning by
  default, promotable to a failure via `--strict`.

## Text/regex limitations (be honest about these)

This is a v0.1 heuristic scanner, not a compiler front-end. Known,
deliberate limitations:

- **No real data-flow or type analysis.** A variable assigned in one
  function and configured in another, a retry client built via a factory
  function, or config values that come from a different file than the call
  site, will not be traced. Field assignments on `retryablehttp` clients are
  matched only within a fixed-size text window after construction, not
  across arbitrary call graphs.
- **No string-literal awareness in balanced-delimiter extraction.** The
  "grab the parenthesized/braced block" logic tracks `(`/`)` and `{`/`}`
  depth character-by-character and does not special-case parens or braces
  that happen to appear inside a Go string literal or comment within that
  block. This is rare in practice for retry option lists and duration
  literals, but is a known gap.
- **No cross-file constant resolution.** A duration passed as a named
  constant (`const retryDelay = 2 * time.Second`) is compared as source text,
  not as its resolved value — two different constant names holding the same
  duration are not recognized as "the same," and the same textual constant
  name used consistently *is* correctly recognized as fixed (since the scan
  compares the literal source text of each `time.Sleep(...)` argument).
- **False positives are possible** wherever a genuinely safe pattern doesn't
  match retrystorm's recognized shapes closely enough (e.g. a hand-rolled
  loop with backoff computed in a helper function called as
  `time.Sleep(nextDelay())` — the argument doesn't reference the loop
  variable syntactically, so retrystorm would flag it as RS001 fixed-delay
  even if `nextDelay()` internally grows the delay each call). This is the
  price of a scanner with no call-graph awareness; it's why every finding
  includes the exact matched source line so a human can immediately confirm
  or dismiss it.
- **False negatives are possible** for any retry construct not in the
  documented list above — other libraries (Resilience4j, Polly, Tenacity,
  `sethvargo/go-retry`, `cenkalti/backoff`, etc.) are not yet supported, nor
  are custom in-house retry wrappers that don't match the four shapes above.

## Roadmap (not in v0.1)

- `cenkalti/backoff` and `sethvargo/go-retry` (two other common Go retry
  libraries).
- Node.js (`async-retry`, `p-retry`) and Python (`tenacity`) equivalents.
- A `--config` file to let teams register their own in-house retry wrapper's
  call shape.
