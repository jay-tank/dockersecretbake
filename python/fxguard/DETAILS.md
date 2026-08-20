# fxguard — Design Details

## Why this exists

Multi-currency financial code has a recurring, deterministic bug class: ISO
4217 defines currencies with non-standard decimal places (JPY/KRW = 0,
BHD/KWD/OMR = 3), but most code is written assuming every currency uses 2
decimal places (dollars/cents). Verified via research at design time: no
existing static linter/checker addresses this — coverage is either
enterprise ERP internal validation or advice blog posts, not an external
CI-gate tool.

This is distinct from two existing reference-only utility-catalog tools,
`centwise` (flags float types used for money) and `graincheck` (flags
major/minor-unit confusion, e.g. dollars vs cents) — neither addresses
currency-specific decimal-place counts.

## Detection approach

AST-based (Python's built-in `ast` module, zero external parser
dependency), using a "context-aware, low-false-positive" pattern: **only
fire when both signals are present in the same scope.**

1. A **2-decimal-assumption operation**:
   - a `* 100` / `/ 100` binary operation, or
   - a format/round call pinned to exactly 2 decimal places (`round(x, 2)`,
     `f"{x:.2f}"`, `"{:.2f}".format(x)`, `"%.2f" % x`).
2. A **non-2-decimal currency code reference**: a string literal matching
   `"JPY"`, `"KRW"`, `"BHD"`, `"KWD"`, or `"OMR"` appearing anywhere in the
   same scope (assignment, comparison, dict key/value, f-string, etc.).

A bare `* 100` with no currency-code signal anywhere nearby is never
flagged — this is a deliberate false-positive control, not an oversight.

### What counts as "the same scope"

A scope is either the module top level, or a single function/method body
(`def`/`async def`). Signals are collected from a scope's own statements
only — descending into a nested function's body does **not** contribute
signals to the outer scope, and vice versa. This means:

- A currency code assigned in an outer function and a `/100` inside a
  nested closure do **not** cross-pollinate and trigger a finding.
- Each function is evaluated independently, so a large file with many
  functions won't have signals bleed across unrelated functions.

This is a lightweight approximation of true lexical scoping (it does not
attempt full data-flow analysis to confirm the currency variable and the
divided amount are the *same* transaction) — deliberately, to keep the
implementation a fast, dependency-free AST pass. See "Explicitly out of
scope" below for what a data-flow-aware version would add.

## Architecture

- **`currencies.py`** — the ISO 4217 non-2-decimal currency table:
  `ZERO_DECIMAL = {"JPY", "KRW"}`, `THREE_DECIMAL = {"BHD", "KWD", "OMR"}`.
- **`models.py`** — `Finding` dataclass (`file`, `line`, `code`, `message`).
- **`scanner.py`** — the AST-based `scan_source()` / `scan_path()`
  implementation: collects per-scope statement lists, finds 2dp operations
  and currency-code references independently, and emits one `Finding` per
  2dp operation in a scope that also contains a currency-code reference.
- **`render.py`** — human-readable (`to_text`) and JSON (`to_json`)
  rendering.
- **`cli.py`** — `fxguard check <path>` (file or directory), exits `1` if
  any finding, `0` otherwise; `--json` output support.

## Package layout

Standard Python **src-layout**, matching `disputeguard`:

```
fxguard/
  src/fxguard/   # importable package
  tests/         # test suite (mirrors src/fxguard structure)
  examples/      # copy-pasteable sample snippets
  docs/          # usage reference
```

## Testing

Fixture-based, inline triple-quoted Python snippets parsed with `ast`:

- True positives: JPY/`/100`, KRW/`*100`, BHD/`.2f`, KWD/`round(x, 2)`.
- False-positive avoidance (the core design guarantee):
  - a bare `/100` with **no** currency-code signal anywhere — zero
    findings;
  - a currency-code reference with **no** 2dp operation — zero findings;
  - a normal 2-decimal currency (USD) alongside a `/100` — zero findings;
  - both signals present, but each in a **different** function scope —
    zero findings.
- `scan_path`: recursive directory scan and single-file scan.

## Explicitly out of scope for v0.1

- **FX002** (stale exchange-rate-timing check) — deferred to v0.2. Requires
  distinguishing "rate captured at creation" vs "rate re-fetched at
  settlement" call sites reliably across arbitrary codebases, which is a
  much larger design surface than a first release warrants.
- A general currency-decimals lookup-table completeness check (verifying a
  codebase's own hardcoded currency-decimals map is complete/correct).
- Any live exchange-rate API integration, or any runtime/dynamic analysis
  — this is a pure static source-code scanner.
- True data-flow analysis confirming the currency variable and the divided
  amount refer to the same transaction (current heuristic is scope-based,
  not flow-based).
