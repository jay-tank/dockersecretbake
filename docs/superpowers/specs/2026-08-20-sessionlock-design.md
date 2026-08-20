# sessionlock — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay (autonomous finalization), pending implementation plan

## Problem

PHP's default session handling (`session.save_handler=files`) locks a
session file for the duration of the request — so if code calls
`session_start()` and then performs a long-running operation (an outbound
HTTP call, `sleep()`, a heavy loop) before the request ends, every other
concurrent request for that same user (e.g. parallel AJAX calls) blocks
until the first one finishes. This is a well-documented, PHP-specific
concurrency footgun with no dedicated static tool — only blog-level
guidance exists. Verified distinct from the existing `hookseal`/
`replayfence` reference utilities (those check webhook signature/replay
hygiene, unrelated to PHP session locking).

## Goal

Ship `sessionlock` v0.1, a PHP static analysis CLI that flags a function
calling `session_start()` and then performing a long-running operation
without releasing the session lock (`session_write_close()`/
`session_abort()`/`session_start(['read_and_close' => true])`) anywhere in
that function.

## Scope (v0.1)

**In scope — one rule:**
- **SL001** (blocker): a function contains a call to `session_start()`
  (without `read_and_close` set to true), AND contains at least one
  "long-running operation" signal (`curl_exec`, `file_get_contents` called
  with a string that looks like a URL, `sleep`/`usleep`, `exec`/
  `shell_exec`, or a method call whose name contains `request`/`fetch`/
  `http` case-insensitively), AND contains no call to
  `session_write_close()` or `session_abort()` anywhere in the same
  function.

**Explicitly out of scope for v0.1** (deferred, not silently missing):
- Cross-function/call-graph analysis (only checks within a single function
  body, matching the low-false-positive, single-scope pattern already
  proven in `fxguard`).
- Framework-specific session handling (Laravel/Symfony sessions have their
  own abstractions layered over PHP sessions) — v0.1 targets raw
  `session_*()` function calls only.
- Any runtime/live-request analysis — pure static source scan.

## Detection approach

AST-based via `nikic/php-parser` (the standard, de facto PHP AST library —
used by PHPStan, Psalm, and most PHP static-analysis tooling), following
the same "both signals in the same scope" false-positive-avoidance pattern
proven in `fxguard` (Python) and `centwise`/`dicelock` (reference utility
catalog): only fire when session_start + a long-op signal + no close call
all coexist in the same function.

## API

```php
use SessionLock\Scanner;

$findings = Scanner::scanSource($phpSourceCode, "example.php");
// findings: array<Finding> (file, line, code, message)

$findings = Scanner::scanPath("./src/");
```

## CLI

```bash
sessionlock check <path> [--json]
```

Exits 1 if any finding, 0 otherwise.

## Architecture

- `src/Finding.php` — value object (file, line, code, message).
- `src/Scanner.php` — the AST-based `scanSource()`/`scanPath()`
  implementation using `nikic/php-parser`.
- `src/Render.php` — text/JSON rendering.
- `bin/sessionlock` — CLI entry point.

## Testing

Fixture-based (PHPUnit): a clean example (session used briefly, no
long-running op, or `read_and_close` used), an SL001 violation example
(session held across a `curl_exec` with no close call), and an explicit
false-positive-avoidance case (a long-running op with NO `session_start()`
anywhere in the function — must produce zero findings).

## Package identity

- **Name:** `sessionlock` (verified free on Packagist and under `jay-tank`
  on GitHub at design time).
- **Ecosystem:** PHP / Packagist (Composer).
- **License:** MIT.
- **Local path:** `packages/php/sessionlock/`.
