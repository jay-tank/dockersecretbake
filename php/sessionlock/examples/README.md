# Examples

- `unsafe_example.php` — `session_start()` held open across a `curl_exec()`
  call with no release call anywhere in the function. Flagged as **SL001**.
- `safe_example.php` — two variants: releasing the lock with
  `session_write_close()` before the long-running operation, and using
  `session_start(['read_and_close' => true])`. Neither is flagged.

Run the scanner against them:

```bash
vendor/bin/sessionlock check examples/unsafe_example.php
vendor/bin/sessionlock check examples/safe_example.php
```

(or `bin/sessionlock` if you installed the package globally / are running
from the package root without `vendor/bin/`.)
