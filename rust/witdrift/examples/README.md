# Examples

`sample-old.wit` / `sample-new.wit` show a `stock` interface evolving in a
way that trips all three v0.1 rules at once:

- `remove` is dropped from `new` (**WD001**).
- `restock`'s `amount` parameter changes type from `u32` to `u64` (**WD002**).
- `item`'s `quantity` field is dropped (**WD003**).

Run it:

```bash
witdrift diff examples/sample-old.wit examples/sample-new.wit
```

```
Found 3 breaking change(s):

  [WD002] (stock) function 'restock' in interface 'stock' changed signature from '(sku: string, amount: u32) -> u32' to '(sku: string, amount: u64) -> u32' — existing callers and implementers are no longer binary-compatible
  [WD001] (stock) function 'remove' in interface 'stock' was removed — importers calling it will fail to link against the new interface
  [WD003] (stock) record 'item' in interface 'stock' removed field 'quantity' — code depending on that field will fail to compile or link
```
