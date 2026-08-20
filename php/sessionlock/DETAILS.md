# sessionlock — Design Details

## Why this exists

PHP's default session save handler (`files`) takes an exclusive lock on the
session's data file for the lifetime of a request that has called
`session_start()`. If that request then performs a long-running operation
before finishing — an outbound HTTP call, `sleep()`, a heavy shell command —
every other concurrent request carrying the same session cookie (typically
parallel AJAX calls from the same page) blocks on that file lock until the
first request completes. This is a well-documented PHP-specific concurrency
footgun with no dedicated static-analysis tool — coverage today is blog
posts and framework-specific advice, not an external CI-gate tool.

Verified distinct from existing reference-only utility-catalog tools
(`hookseal`, `replayfence`), which check webhook signature/replay hygiene —
unrelated to PHP session locking.

## Detection approach

AST-based, using [`nikic/php-parser`](https://github.com/nikic/PHP-Parser) —
the de facto PHP AST library used by PHPStan, Psalm, and most PHP
static-analysis tooling. Follows the same "all signals in the same scope"
false-positive-avoidance pattern already proven in `fxguard` (Python) and
the `centwise`/`dicelock` reference utility catalog: only fire when
`session_start()`, a long-running-operation signal, **and** the absence of
a release call all coexist in the same function.

### What counts as "the same scope"

A scope is a single function-like node's own body: a top-level `function`,
a class method, a closure, or an arrow function. Each function-like node in
the file is collected and analyzed independently. When walking a scope's
own body to collect signals, the walker stops at any nested function-like
node's boundary — it does not descend into a nested closure to pull its
signals into the outer scope, and a nested closure is analyzed completely
separately as its own scope. This means:

- A `session_start()` in one function and a `curl_exec()` in an unrelated
  sibling function never cross-pollinate into a false finding.
- A long-running operation inside a nested closure defined inside a
  function that called `session_start()` is evaluated as part of that
  closure's own scope, not folded into the outer function's scope (and vice
  versa).

This is a lightweight, dependency-graph-free approximation of lexical
scoping — deliberately, to keep the analysis fast and to avoid needing full
data-flow/call-graph analysis. See "Explicitly out of scope" below.

### The three conditions

1. **`session_start()` without a `read_and_close` release.** A call is only
   counted as "opening the lock" if it does not pass
   `['read_and_close' => true]` — that option releases the read lock
   immediately, so it can never contribute to SL001.
2. **A long-running-operation signal**, one of:
   - `curl_exec(...)`
   - `file_get_contents(...)` whose first argument is a string literal
     matching a URL scheme (`scheme://...`) — a local-path argument like
     `/var/www/data.txt` does not count.
   - `sleep(...)` / `usleep(...)`
   - `exec(...)` / `shell_exec(...)`
   - a method call whose method name contains `request`, `fetch`, or
     `http`, case-insensitively (e.g. `$client->sendRequest()`,
     `$http->get()`), covering the common HTTP-client-object pattern that a
     bare function-name check would miss.
3. **No release call anywhere in the same scope**: neither
   `session_write_close()` nor `session_abort()` appears in the function,
   regardless of where the long-running operation sits relative to it. (A
   release call anywhere in the function is enough to clear the finding —
   v0.1 does not attempt to verify the release happens *before* the
   long-running operation via control-flow analysis; see below.)

All three must hold in the same function for SL001 to fire.

## False-positive-avoidance guarantee

A long-running-operation signal with **no** `session_start()` anywhere in
the function produces zero findings — verified explicitly in
`ScannerTest::testNoFindingWhenNoSessionStartAtAll`. This mirrors the
sibling `fxguard` design: a single suspicious signal is never enough on its
own; both (here, all three) conditions must coexist in one scope.

## Architecture

- **`src/Finding.php`** — `Finding` value object (`file`, `line`, `code`,
  `message`), with `toArray()` and `__toString()`.
- **`src/Scanner.php`** — the AST-based `scanSource()` / `scanPath()`
  implementation: collects every function-like node in the file, then for
  each one walks its own body (stopping at nested function-like
  boundaries) to detect the three SL001 conditions.
- **`src/Render.php`** — text and JSON rendering of `Finding[]`.
- **`bin/sessionlock`** — the CLI entry point (`sessionlock check <path>
  [--json]`).

## Explicitly out of scope for v0.1

- **Cross-function/call-graph analysis.** If function A calls
  `session_start()` and then calls function B which does the `curl_exec()`,
  v0.1 does not follow that call — matching the low-false-positive,
  single-scope pattern already proven in `fxguard`.
- **Control-flow-ordering verification.** v0.1 checks for the *presence* of
  a release call anywhere in the function, not that it occurs strictly
  before the long-running operation on every code path. A release call
  placed after the long-running operation (which would not actually help)
  is treated the same as one placed before it. Tightening this to
  path-sensitive analysis is a natural v0.2 candidate.
- **Framework-specific session handling.** Laravel and Symfony layer their
  own session abstractions over PHP's native sessions; v0.1 targets raw
  `session_*()` function calls only.
- **Runtime/live-request analysis.** Purely a static source scan — no
  request execution, no live lock-contention measurement.

## Testing

Fixture-based, via PHPUnit (`tests/ScannerTest.php`, `tests/RenderTest.php`):

- SL001 true positive (`session_start()` + `curl_exec()`, no release call).
- False-positive-avoidance: a long-running-operation signal with no
  `session_start()` anywhere in the function — zero findings.
- A clean example: `session_start()` with only short session-array access,
  no long-running-operation signal — zero findings.
- `session_start()` + long-op + explicit `session_write_close()` present —
  not flagged.
- `session_abort()` and `read_and_close` release variants — not flagged.
- `sleep()`, `file_get_contents()` with a URL argument, and an
  HTTP-client-style method call as independent long-op signals.
- `file_get_contents()` with a local-path argument — not treated as a
  long-op signal.
- Scope isolation across sibling functions.
- `scanPath()` recursing into nested directories.

## Package identity

- **Name:** `sessionlock` (verified free on Packagist and under `jay-tank`
  on GitHub at design time).
- **Ecosystem:** PHP / Packagist (Composer).
- **License:** MIT.
