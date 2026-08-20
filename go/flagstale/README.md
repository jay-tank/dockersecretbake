# flagstale

Find feature-flag checks in your source code that are now dead code.

Feature flags get checked into code (`if flags.IsEnabled("new-checkout")`),
but once a flag platform reports a flag at 100% rollout or permanently
killed at 0%, the `if`/`else` branches built around it stop being
conditional — one side is always taken, and nothing ever deletes the code.
This is "flag debt": a well-known, purely manual cleanup chore today.
flagstale makes it a deterministic, CI-friendly check by statically grepping
your source for flag-check call sites and cross-referencing them against a
flag-state export from whatever platform you use.

## What it checks (v0.1)

- **FS001** (blocker) — a flag check references a flag marked
  `fully_rolled_out` (100%). The `if`-branch is always taken now; an
  `else`-branch, if present, is dead code.
- **FS002** (blocker) — a flag check references a flag marked `killed`
  (permanently 0%). The `if`-branch is dead code; an `else`-branch, if
  present, is now unconditional.
- **FS003** (warning) — a flag check references a key that does not appear
  in the flag-state file at all — likely a flag fully deleted from the
  platform whose code was never cleaned up, or a typo'd key. This never
  fails the build by itself; see [exit codes](#exit-codes).

## What it scans

flagstale recognizes a small, documented set of common flag-check call
shapes via text-pattern matching (not an AST or type-checker):

| Language       | Recognized call shapes                                          |
|----------------|-------------------------------------------------------------------|
| Go             | `<pkg>.IsEnabled("key")`                                          |
| JavaScript/TS  | `featureFlag('key')`, `<obj>.isEnabled('key')`, `<obj>.variation('key', ...)` |
| Python         | `is_enabled("key")`, `<obj>.variation("key", ...)`               |

This is intentionally a small, honest set, not an exhaustive SDK catalogue.
See [DETAILS.md](DETAILS.md) for exactly how matching works and its known
false-positive/false-negative cases (e.g. a flag key built via string
concatenation or passed as a variable is never matched).

## Install

```sh
go install github.com/jay-tank/flagstale@latest
```

## Usage

```sh
flagstale scan ./src flags.json
flagstale scan ./src flags.yaml --json
```

The flag-state file maps flag key to status and is JSON or YAML:

```json
{
  "new-checkout": "fully_rolled_out",
  "legacy-cart": "killed",
  "dark-mode": "active"
}
```

Exit codes: `0` clean or warnings-only (FS003), `1` at least one blocker
finding (FS001/FS002), `2` usage/IO/parse error. See
[docs/USAGE.md](docs/USAGE.md) for CI wiring and how to read findings.

## Scope

flagstale reads plain source files under a directory (skipping `.git`,
`node_modules`, `vendor`, `__pycache__`) and a flat flag-state export. It
does not talk to any flag platform's API, does not parse an AST, and does
not track flag checks split across multiple lines or built dynamically.
It answers one narrow, high-value question: *given what my flag platform
already told me about a flag's status, which branches in my code can I
delete right now?*

## License

MIT — see [LICENSE](LICENSE).
