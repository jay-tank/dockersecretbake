# Examples

- `bare_discard.py` -- AL001 (blocker): return value fully discarded.
- `near_miss_unused_var.py` -- AL002 (warning): assigned to a variable, but never used again; includes a comprehension variant.
- `clean_stored_and_used.py` -- safe: stored and awaited.
- `clean_done_callback.py` -- safe: `.add_done_callback()` chained directly.
- `clean_instance_attribute_set.py` -- safe: stored in an instance-attribute set (the pattern recommended by the asyncio docs).

Run:

```bash
asyncleak examples/
```
