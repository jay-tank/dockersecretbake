# Usage

## Install

```bash
composer require jay-tank/idorguard --dev
```

## CLI

```bash
vendor/bin/idorguard check <path> [--json]
```

- `<path>` may be a single `.php` file or a directory (scanned recursively
  for `.php` files).
- `--json` prints findings as a JSON array instead of human-readable text.
- Exit code is `1` when findings exist, `0` otherwise — safe to drop into CI.

### Example

```bash
$ vendor/bin/idorguard check examples/UnsafeExample.php
examples/UnsafeExample.php:9: IDG001 Method show() receives a route-model-bound parameter ($invoice) but has no visible authorization check (no ->authorize(), Gate::, ->can()/->cannot(), or abort_if()/abort_unless() call) in its body.

idorguard: 1 finding(s).
```

```bash
$ vendor/bin/idorguard check examples/SafeExample.php
idorguard: 0 finding(s).
```

```bash
$ vendor/bin/idorguard check examples/UnsafeExample.php --json
[
    {
        "file": "examples/UnsafeExample.php",
        "line": 9,
        "code": "IDG001",
        "message": "Method show() receives a route-model-bound parameter ($invoice) but has no visible authorization check (no ->authorize(), Gate::, ->can()/->cannot(), or abort_if()/abort_unless() call) in its body."
    }
]
```

## Library API

```php
use IdorGuard\Scanner;

$findings = Scanner::scanSource($phpSourceCode, "InvoiceController.php");
$findings = Scanner::scanPath("./app/Http/Controllers");
```

Both return `IdorGuard\Finding[]`. Each `Finding` exposes `file`, `line`,
`code`, and `message` (readonly properties), plus `toArray()` and
`__toString()`.

```php
use IdorGuard\Render;

echo Render::text($findings);
echo Render::json($findings);
```

## Rules

### IDG001 (blocker)

Fires when a public method on a controller-like class (its own class name
or the class it `extends` ends in `Controller`) has:

1. A parameter whose type hint is a plain class name that is not one of a
   small excluded list of framework helper types (`Request`, `Response`,
   `Redirector`, `Validator`, `FilesystemAdapter`, `UploadedFile`, `Carbon`,
   `Closure`, `Collection`, `View`, `JsonResponse`, matched
   case-insensitively as a substring) — treated as a route-model-bound
   Eloquent model, **and**
2. No call anywhere in the method body to `->authorize(...)`,
   `->authorizeForUser(...)`, `->can(...)`, `->cannot(...)`,
   `->allows(...)`, `->denies(...)`, any static call on a class containing
   `Gate` (e.g. `Gate::allows(...)`), or `abort_if(...)`/`abort_unless(...)`.

Both conditions must hold for IDG001 to fire. The check is presence-based:
any authorization-signal call anywhere in the method body clears the
finding, regardless of which variable it references — see DETAILS.md for
why, and for the v0.2 candidate of true argument-flow tracking.

## Scope (v0.1)

- Laravel-specific controller-shape heuristic (`*Controller` class name).
- Presence-based authorization-signal detection, not argument-matching or
  control-flow-sensitive.
- Pure static source analysis — no runtime/live-request behavior is
  inspected.
