# Examples

`sample-old.rs` / `sample-new.rs` show an `Account` struct evolving in a
way that trips all three v0.1 rules at once:

- `balance_cents` is dropped from `new` with no default (**SD001**).
- `email`'s wire name changes from `email` to `emailAddress` with no
  `#[serde(alias = "email")]` kept (**SD002**).
- `name`'s previously-accepted `acct_name` alias is dropped (**SD003**).

Run it:

```bash
serdedrift diff examples/sample-old.rs examples/sample-new.rs
```

```
Found 3 breaking change(s):

  [SD001] (Account) field 'balance_cents' (wire name 'balance_cents') was removed and no other field covers that wire name — old serialized data with this field will fail to deserialize
  [SD002] (Account) field 'email' wire name changed from 'email' to 'emailAddress' with no '#[serde(alias = "email")]' — old serialized data will fail to populate this field
  [SD003] (Account) field 'name' dropped previously accepted wire name 'acct_name' — payloads from older clients using that name will fail to populate this field
```
