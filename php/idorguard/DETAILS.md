# idorguard — Design Details

## Why this exists

Laravel's route model binding is convenient and dangerous in the same
breath: a route like `Route::get('/invoices/{invoice}', ...)` causes
Laravel to run `Invoice::findOrFail($id)` (or a custom binding) and inject
the resulting Eloquent model directly as a typed controller parameter,
*before* the method body runs. Nothing about this mechanism enforces that
the currently authenticated user is allowed to see, edit, or delete that
particular row — ownership/authorization is left entirely to the developer
to add by hand, every single time, in every action that takes a bound
model. Forgetting it is silent: the code compiles, the route works, tests
that only check "as the owning user" pass, and the bug only becomes visible
when someone changes the ID in the URL. This is a well-known Laravel/IDOR
pattern (OWASP API1:2023 — Broken Object Level Authorization) with, at
research time, no dedicated static analyzer: general controller/route
analysis tools (e.g. Laravel Ranger) resolve route-binding *types*, not
authorization *coverage*.

Verified distinct from the 20 sibling packages in this portfolio and from
the ~148-entry reference utility catalog — in particular from
`entitlementguard` (Node; App Store/Play subscription notification-matrix
coverage) and `scopeward` (Java; `StructuredTaskScope` cancellation
contracts), which check unrelated mechanisms.

## Detection approach

AST-based, using [`nikic/php-parser`](https://github.com/nikic/PHP-Parser).
For each class that "looks like" a Laravel controller (its own name ends in
`Controller`, or it `extends` a class whose name ends in `Controller`),
every public, non-magic, non-static method is inspected:

1. **Does it have a route-model-bound parameter?** The first parameter
   whose type hint is a plain class name (`Node\Name`, including the
   unwrapped inner type of a nullable `?Type`) and whose type name does
   *not* contain one of a small excluded-type list (`request`, `response`,
   `redirector`, `validator`, `filesystemadapter`, `uploadedfile`, `carbon`,
   `closure`, `collection`, `view`, `jsonresponse`) is treated as a
   route-model-bound Eloquent model. Union/intersection-typed parameters
   are skipped rather than guessed at. A method with no such parameter has
   nothing to check and is never flagged.
2. **Is there a visible authorization signal anywhere in the method body?**
   The whole method body (including nested blocks, but this is a simple
   presence walk, not scoped per function-like the way `sessionlock` is —
   nested closures inside a controller action are rare and, if present,
   their own authorize-style calls still count as evidence the developer
   was thinking about authorization in this method) is walked for any of:
   - a method call named `authorize`, `authorizeForUser`, `can`, `cannot`,
     `allows`, or `denies` (covers `$this->authorize(...)`,
     `$user->can(...)`, `$request->user()->cannot(...)`, etc.)
   - a static call on a class whose name contains `Gate`
     (`Gate::allows(...)`, `Gate::authorize(...)`, `Gate::denies(...)`)
   - a function call to `abort_if(...)` or `abort_unless(...)` (the common
     `abort_unless($model->user_id === auth()->id(), 403)` idiom)

   If any of these appear anywhere in the method, IDG001 does not fire —
   deliberately presence-based rather than control-flow- or
   argument-sensitive, to keep v0.1 simple and false-positive-averse. (A
   check that authorizes the *wrong* variable, e.g. checking a different
   model than the one returned, is a known v0.1 blind spot — see below.)

If a route-model-bound parameter exists **and** no such signal is found
anywhere in the method body, IDG001 fires once per method, at the method's
declaration line.

## False-positive-avoidance guarantee

- Non-controller classes (plain services, jobs, anything not named/derived
  `*Controller`) are never scanned — verified in
  `testDoesNotFlagNonControllerClasses`.
- `FormRequest`-typed parameters (`StoreInvoiceRequest`) are excluded by
  name-substring match, since they carry their own `authorize()` method and
  are not a route-model-bound entity — verified in
  `testDoesNotFlagFormRequestTypedParams`.
- Scalar-typed parameters (`int $id`) never trigger a finding — only a
  class-name type hint counts as "model-bound" — verified in
  `testDoesNotFlagMethodsWithNoClassTypedParam`.
- Non-public methods and the constructor are never scanned — verified in
  `testDoesNotFlagNonPublicMethods` / `testDoesNotFlagConstructorInjection`.
- Nullable model parameters (`?Invoice $invoice = null`) are still detected
  as model-bound, and are cleared by the same authorization signals —
  verified in `testDoesNotFlagNullableModelParamWhenAuthorized` /
  `testFlagsNullableModelParamWhenUnauthorized`.

## Architecture

- **`src/Finding.php`** — `Finding` value object (`file`, `line`, `code`,
  `message`), with `toArray()` and `__toString()`.
- **`src/Scanner.php`** — the AST-based `scanSource()` / `scanPath()`
  implementation: collects every class in the file, filters to
  controller-like classes, then for each public method checks for a
  model-bound parameter and an authorization signal.
- **`src/Render.php`** — text and JSON rendering of `Finding[]`.
- **`bin/idorguard`** — the CLI entry point (`idorguard check <path>
  [--json]`).

## Explicitly out of scope for v0.1

- **Verifying the authorization check targets the right model.** IDG001
  only checks that *some* authorization-signal call exists in the method
  body — it does not verify the check's arguments reference the same
  parameter that was route-model-bound. A method that calls
  `$this->authorize('view', $someOtherModel)` while never checking
  `$invoice` is not flagged. This is a deliberate v0.1 simplification to
  avoid the false-positive risk of over-fitting argument matching; true
  argument-flow tracking is a natural v0.2 candidate.
- **`FormRequest::authorize()` cross-referencing.** If authorization
  actually happens inside a custom `FormRequest::authorize()` method
  instead of the controller action, v0.1 does not follow that — the
  `Request` parameter itself is excluded from model-binding detection
  rather than treated as a satisfied check.
- **Non-Laravel frameworks.** The controller/method-shape heuristic
  (`*Controller` class name) is Laravel-specific.
- **Policy-class existence/coverage cross-referencing.** v0.1 does not
  check whether an `InvoicePolicy` class exists or whether its methods
  cover all actions — only whether an authorization *call* appears.
- **Runtime/live-request analysis.** Purely a static source scan.

## Testing

Fixture-based, via PHPUnit (`tests/ScannerTest.php`, `tests/RenderTest.php`):

- IDG001 true positive: route-model-bound parameter, no authorization call.
- Not flagged: `$this->authorize(...)`, `Gate::authorize(...)`, `->can()`
  combined with a manual `abort(403)`, and `abort_unless(...)`.
- False-positive avoidance: non-controller classes, `FormRequest`-typed
  params, scalar-typed params, non-public methods, constructor injection.
- Nullable model parameter, both flagged and cleared variants.
- Malformed/unparsable source handled gracefully (empty result, no crash).
- `scanPath()` on a missing path and on a real fixture directory
  (recursive `.php` discovery).

## Package identity

- **Name:** `idorguard` (verified free on Packagist and under `jay-tank`
  on GitHub at design time).
- **Ecosystem:** PHP / Packagist (Composer).
- **License:** MIT.
