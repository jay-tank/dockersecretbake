# sessionlock

[![Packagist](https://img.shields.io/packagist/v/jay-tank/sessionlock.svg)](https://packagist.org/packages/jay-tank/sessionlock)

Catches a PHP-specific concurrency footgun: PHP's default session handler
(`session.save_handler=files`) locks the session file for the duration of
the request. If code calls `session_start()` and then performs a
long-running operation (an outbound HTTP call, `sleep()`, a shell command)
before the request ends, every other concurrent request for that same
session — e.g. parallel AJAX calls from the same browser tab — blocks until
the first one finishes.

This is well-documented, PHP-specific, and easy to introduce by accident.
No dedicated static tool checks for it today — only blog-level guidance
exists.

## Quick start

```bash
composer require jay-tank/sessionlock --dev
vendor/bin/sessionlock check ./src
```

Built on [`nikic/php-parser`](https://github.com/nikic/PHP-Parser) — the
same AST library used by PHPStan and Psalm.

## Example

```php
function fetchUserFeed(string $userId): array
{
    session_start();

    $ch = curl_init("https://example.com/api/feed?user={$userId}");
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    $response = curl_exec($ch);   // session lock held during this call
    curl_close($ch);

    $_SESSION['last_feed_fetch'] = time();

    return json_decode($response, true) ?? [];
}
```

```
$ vendor/bin/sessionlock check example.php
example.php:9: SL001 session_start() is held across a long-running operation in this function with no session_write_close()/session_abort() call -- concurrent requests for the same session will block until this request finishes.

sessionlock: 1 finding(s).
```

Exit code is `1` when findings exist, `0` otherwise — safe to drop straight
into CI.

## Library API

```php
use SessionLock\Scanner;

$findings = Scanner::scanSource($phpSourceCode, "example.php");
$findings = Scanner::scanPath("./src/");
```

## v0.1 scope

- One rule: **SL001** — `session_start()` (without `read_and_close`) plus a
  long-running-operation signal (`curl_exec`, `file_get_contents` with a
  URL-like argument, `sleep`/`usleep`, `exec`/`shell_exec`, or a
  `*request*`/`*fetch*`/`*http*` method call) in the same function, with no
  `session_write_close()`/`session_abort()` anywhere in that function.
- Fires only when **all** signals are present in the same function scope —
  a long-running operation with no `session_start()` anywhere nearby is
  never flagged, to keep false positives low.
- Not in scope yet: cross-function/call-graph analysis, framework session
  abstractions (Laravel/Symfony), any runtime/live-request integration.

See [DETAILS.md](DETAILS.md) for the full design, and
[docs/USAGE.md](docs/USAGE.md) for the complete API/CLI reference.

## Examples

See [examples/](examples/) for a snippet with the bug and ones handling it
correctly.

## License

MIT
