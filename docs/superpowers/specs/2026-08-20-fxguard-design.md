# fxguard — Design Spec

**Date:** 2026-08-20
**Status:** Approved by Jay (autonomous finalization per Jay's explicit request to proceed without excessive questions), pending implementation plan

## Problem

Multi-currency financial code has two well-documented, recurring bug
classes that no existing static tool checks for:

1. **Decimal-precision assumption bugs.** Most currencies use 2 decimal
   places (dollars/cents), but ISO 4217 defines exceptions: JPY and KRW use
   0 decimal places (no sub-unit), while BHD, KWD, and OMR use 3. Code that
   hardcodes a "divide/multiply by 100" cents conversion, or formats an
   amount to exactly 2 decimal places, silently produces a 100x or 1000x
   error when the currency is one of these exceptions.
2. **Stale exchange-rate-timing bugs.** A transaction/invoice should lock
   in the exchange rate at the moment it's created; code that re-fetches a
   live rate later (at settlement or display time) for a value that should
   reference the originally captured rate produces incorrect, non-auditable
   totals — a compliance issue as well as a correctness one.

Verified via research: no dedicated static linter/checker addresses either
pattern. Existing coverage is either enterprise ERP internal validation
(NetSuite/SAP) or advice blog posts, not an external CI-gate tool. This is
distinct from two existing (Go, utility-catalog, reference-only — never to
be converted into a package) tools: `centwise` (flags float types used for
money) and `graincheck` (flags major/minor-unit confusion, e.g. dollars vs
cents). Neither of those addresses currency-specific decimal-place counts
or exchange-rate capture timing.

## Goal

Ship `fxguard` v0.1, a Python static analysis CLI that scans source code
for the decimal-precision assumption bug (the more concrete, higher-value,
more deterministically-detectable of the two patterns) and gates CI on it.

## Scope (v0.1)

**In scope — one rule, kept tight for a defensible v0.1:**
- **FX001** (blocker): a monetary value clearly associated with a
  non-2-decimal currency (JPY, KRW = 0 decimals; BHD, KWD, OMR = 3
  decimals) is processed through a hardcoded 2-decimal assumption — a
  `* 100` / `/ 100` cents-conversion operation, or a format/round call
  pinned to 2 decimal places — in the same function/nearby scope as a
  reference to one of these currency codes.

**Explicitly out of scope for v0.1** (deferred, not silently missing):
- **FX002** (stale exchange-rate-timing check) — a real, valuable pattern,
  but harder to detect deterministically with low false positives (requires
  distinguishing "rate captured at creation" vs "rate re-fetched at
  settlement" call sites reliably across arbitrary codebases) — too large a
  gap for a static AST heuristic without a lot more design work than is
  warranted for a first release. Deferred to v0.2 once FX001 is proven out.
- A general currency-decimals lookup-table completeness check (verifying a
  codebase's own hardcoded currency-decimals map is complete/correct) —
  possible v0.2 addition, not core to v0.1.
- Any live exchange-rate API integration, any runtime/dynamic analysis —
  this is a pure static source-code scanner, matching the offline,
  zero-network pattern of the existing utility catalog's static tools
  (though this is a fresh Python implementation, not a converted utility).

## Detection approach

AST-based (Python's built-in `ast` module, no external parser dependency),
following the same "context-aware, low-false-positive" pattern already
proven out in the reference utility catalog (e.g. `centwise`, `dicelock`):
only fire when BOTH signals are present in the same scope — (1) a
recognizable 2-decimal-assumption operation, AND (2) a recognizable
non-2-decimal currency code reference — never flag a bare `* 100` with no
currency-code signal nearby, to keep false positives low.

Currency code recognition: match against ISO 4217 currency code strings
(`"JPY"`, `"KRW"`, `"BHD"`, `"KWD"`, `"OMR"`) appearing as string literals,
dict keys/values, or variable names containing these codes, within the
same function as the flagged operation.

## Architecture

- **`currencies.py`** — the ISO 4217 non-2-decimal currency table (a small,
  explicit, well-documented data module — 0-decimal and 3-decimal currency
  code sets).
- **`scanner.py`** — AST visitor that walks a Python source file, finds
  functions containing both a 2-decimal-assumption operation and a
  non-2-decimal currency code reference, and produces `Finding` objects.
- **`models.py`** — `Finding` dataclass (file, line, code, message).
- **`cli.py`** — `fxguard check <path>` (file or directory), exits 1 if any
  finding, 0 otherwise; `--json` output support.
- **`render.py`** — human-readable and JSON rendering.

This mirrors `disputeguard`'s src-layout convention
(`src/fxguard/...`) already established in this workspace, for consistency
across the portfolio.

## Testing

Fixture-based: `examples/`/`tests/fixtures/` hold sample Python source
files — one demonstrating the FX001 bug clearly (e.g. a JPY amount run
through a `/100` cents conversion), one demonstrating the safe case (a JPY
amount handled with 0-decimal-aware logic, or a USD amount correctly using
`/100`), and edge cases (bare `/100` with no currency signal — should NOT
fire, to prove the low-false-positive design holds).

## Package identity

- **Name:** `fxguard` (verified free on PyPI and under `jay-tank` on GitHub
  at design time, alongside `fxsentry`/`fxfence`/`currencyguard`).
- **Ecosystem:** Python / PyPI.
- **License:** MIT.
- **Local path:** `packages/python/fxguard/`.

## Open items for the implementation plan

None — scope finalized directly per Jay's explicit request to proceed
without further clarifying questions. Next step is `writing-plans`.
