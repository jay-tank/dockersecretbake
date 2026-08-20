# serdedrift

[![CI](https://github.com/jay-tank/serdedrift/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/serdedrift/actions/workflows/ci.yml)
[![Crates.io](https://img.shields.io/crates/v/serdedrift.svg)](https://crates.io/crates/serdedrift)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Diffs two versions of Rust source and flags serde struct/enum
wire-format breaking changes — a field renamed or removed without an
alias — as CI-gating blockers, **before** they ship and break
deserialization of data (or messages) produced by an older version.

Every Rust service that persists serialized state (event logs, sled/rocksdb
records, cached blobs) or exchanges messages across versions (queues,
distributed workers, rolling deploys) hits this the same way eventually: a
struct field gets renamed or dropped for a good reason, `cargo build`
passes, `cargo test` passes, and then production data written by the old
binary silently fails to deserialize — or worse, deserializes with a
default and drops a field. `#[serde(alias = "...")]` is the documented
fix, but nothing today checks that it was actually applied at the moment
a field's wire name changes. `serdedrift` verifies it.

## Quick start

```bash
cargo install serdedrift
serdedrift diff examples/sample-old.rs examples/sample-new.rs
```

```
Found 3 breaking change(s):

  [SD001] (Account) field 'balance_cents' (wire name 'balance_cents') was removed and no other field covers that wire name — old serialized data with this field will fail to deserialize
  [SD002] (Account) field 'email' wire name changed from 'email' to 'emailAddress' with no '#[serde(alias = "email")]' — old serialized data will fail to populate this field
  [SD003] (Account) field 'name' dropped previously accepted wire name 'acct_name' — payloads from older clients using that name will fail to populate this field
```

Exit code `1` on any finding — wire it into CI on every PR that touches a
`#[derive(Serialize, Deserialize)]` type.

## v0.1 scope

- Three deterministic checks, all treated as blockers: field/variant
  removed with no default and no alias covering it (SD001), field
  renamed without `#[serde(alias = "<old name>")]` (SD002), a
  previously-accepted alias dropped (SD003).
- Parses Rust source with the real `syn` crate — no hand-rolled parser —
  and reads `#[serde(rename)]`, `#[serde(alias)]`, `#[serde(rename_all)]`,
  `#[serde(default)]`, `#[serde(skip)]`/`#[serde(skip_deserializing)]`,
  and `Option<_>` fields (implicitly defaultable).
- Not yet covered: enum tagging-representation changes (internally- vs
  externally-tagged), cross-file type resolution, `#[serde(flatten)]`,
  multi-crate workspace scanning — deferred to v0.2.

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete CLI/exit-code reference.

## License

MIT
