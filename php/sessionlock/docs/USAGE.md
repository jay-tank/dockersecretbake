# Usage

## Install

```bash
composer require jay-tank/sessionlock --dev
```

## CLI

```bash
vendor/bin/sessionlock check <path> [--json]
```

- `<path>` may be a single `.php` file or a directory (scanned recursively
  for `.php` files).
- `--json` prints findings as a JSON array instead of human-readable text.
- Exit code is `1` when findings exist, `0` otherwise — safe to drop into CI.

### Example

```bash
$ vendor/bin/sessionlock check examples/unsafe_example.php
examples/unsafe_example.php:9: SL001 session_start() is held across a long-running operation in this function with no session_write_close()/session_abort() call -- concurrent requests for the same session will block until this request finishes.

sessionlock: 1 finding(s).
```

```bash
$ vendor/bin/sessionlock check examples/safe_example.php
sessionlock: 0 finding(s).
```

```bash
$ vendor/bin/sessionlock check examples/unsafe_example.php --json
[
    {
        "file": "examples/unsafe_example.php",
        "line": 9,
        "code": "SL001",
        "message": "session_start() is held across a long-running operation in this function with no session_write_close()/session_abort() call -- concurrent requests for the same session will block until this request finishes."
    }
]
```

## Library API

```php
use SessionLock\Scanner;

$findings = Scanner::scanSource($phpSourceCode, "example.php");
$findings = Scanner::scanPath("./src/");
```

Both return `SessionLock\Finding[]`. Each `Finding` exposes `file`, `line`,
`code`, and `message` (readonly properties), plus `toArray()` and
`__toString()`.

```php
use SessionLock\Render;

echo Render::text($findings);
echo Render::json($findings);
```

## Rules

### SL001 (blocker)

Fires when, within a single function/method/closure body:

1. `session_start()` is called without `['read_and_close' => true]`, **and**
2. at least one long-running-operation signal is present:
   - `curl_exec(...)`
   - `file_get_contents(...)` where the first argument is a string literal
     that looks like a URL (`scheme://...`)
   - `sleep(...)` / `usleep(...)`
   - `exec(...)` / `shell_exec(...)`
   - a method call whose name contains `request`, `fetch`, or `http`
     (case-insensitive), e.g. `$client->sendRequest(...)`
3. **and** neither `session_write_close()` nor `session_abort()` is called
   anywhere in the same function.

All three conditions must hold in the *same* function scope. A long-running
operation with no `session_start()` anywhere in the function is never
flagged, and a `session_start()` released via `session_write_close()` /
`session_abort()` / `read_and_close` before or after the long-running call
is never flagged either, as long as the release call exists somewhere in
that function.

## Scope (v0.1)

- Single-function-scope analysis only — no cross-function/call-graph
  analysis. A nested closure's signals do not bleed into its enclosing
  function's scope, and vice versa; each function-like node is analyzed
  independently.
- Raw `session_*()` calls only — framework session abstractions (Laravel,
  Symfony) are not modeled in v0.1.
- Pure static source analysis — no runtime/live-request behavior is
  inspected.
