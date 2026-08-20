# Examples

- `UnsafeExample.php` -- a route-model-bound `Invoice $invoice` parameter
  with no authorization check in the method body. `idorguard` flags this.
- `SafeExample.php` -- the same route, but `$this->authorize('view', $invoice)`
  runs first. `idorguard` does not flag this.

Run:

```bash
vendor/bin/idorguard check examples/
```
