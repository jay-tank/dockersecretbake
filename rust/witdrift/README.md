# witdrift

[![CI](https://github.com/jay-tank/witdrift/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/witdrift/actions/workflows/ci.yml)
[![Crates.io](https://img.shields.io/crates/v/witdrift.svg)](https://crates.io/crates/witdrift)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Diffs two versions of a WIT (WebAssembly Interface Types) interface
definition and flags breaking changes as CI-gating blockers — **before** a
component's interface version is bumped.

No dedicated open-source tool does this today: `wit-parser`'s own `Resolve`
type has semver-based *merging* for combining compatible interface versions
at build time, but that silently *assumes* compatibility rather than
*verifying* it. `witdrift` verifies it.

## Quick start

```bash
cargo install witdrift
witdrift diff examples/sample-old.wit examples/sample-new.wit
```

```
Found 3 breaking change(s):

  [WD002] (stock) function 'restock' in interface 'stock' changed signature from '(sku: string, amount: u32) -> u32' to '(sku: string, amount: u64) -> u32' — existing callers and implementers are no longer binary-compatible
  [WD001] (stock) function 'remove' in interface 'stock' was removed — importers calling it will fail to link against the new interface
  [WD003] (stock) record 'item' in interface 'stock' removed field 'quantity' — code depending on that field will fail to compile or link
```

Exit code `1` on any finding — wire it into CI right before a WIT
interface's version gets bumped.

## v0.1 scope

- Three deterministic checks, all treated as blockers: function removed
  (WD001), function signature changed — params or return type (WD002),
  record field removed (WD003).
- Parses single self-contained `.wit` interface files using the official
  `wit-parser` crate (Bytecode Alliance).
- Not yet covered: full WIT structural-subtyping-aware breaking-change
  detection (variant/enum case addition, resource method changes,
  multi-file WIT package resolution) — deferred to v0.2.

See [DETAILS.md](DETAILS.md) for the full design and
[docs/USAGE.md](docs/USAGE.md) for the complete CLI/exit-code reference.

## License

MIT
