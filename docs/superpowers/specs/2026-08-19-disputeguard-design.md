# disputeguard — Design Spec

**Date:** 2026-08-19
**Status:** Approved by Jay, pending implementation plan

## Problem

When a customer disputes a card charge (a chargeback), the merchant has a
short representment window (days, not weeks) to submit evidence proving the
charge was legitimate. If that evidence is weak, incomplete, or missing a
network-required element, the dispute is auto-lost regardless of merits —
there's no second attempt.

Checking "is this evidence bundle actually good enough before I submit it?"
is currently either done manually, or bought as an expensive SaaS platform
(Stripe Smart Disputes, Chargeflow, Lorikeet, Fini). Verified via web
research: **no open-source library does this today.** This is a genuine,
current gap, and judging evidence *sufficiency* (not just presence) is a
task that fundamentally requires language understanding — a deterministic
rule can check "is there a tracking number field," but not "does this
customer email actually prove they received the item."

## Goal

Ship `disputeguard`, a Python package (library + thin CLI) that takes a
merchant's dispute-evidence bundle and reason code, and returns a structured
report of what satisfies Visa's evidence requirements, what's weak, and what
to fix — before submission.

## Scope (v0.1)

**In scope:**
- Visa only, top 5-6 reason codes by dispute volume (e.g. fraud,
  product-not-received, not-as-described, duplicate processing,
  credit-not-processed).
- Deterministic structural-completeness gate (no LLM, no network call).
- LLM-judgment layer for content sufficiency, with a pluggable provider
  interface.
- Built-in providers: OpenAI, Anthropic, and Ollama (local/free model) —
  Ollama support specifically to remove the "need an API key just to try it"
  adoption barrier.
- A `rules-only` mode (`provider=None`) that runs only the deterministic
  gate — no LLM required at all. This is the zero-friction first-run path.
- Sync (`check_evidence`) and async (`acheck_evidence`) APIs.
- Thin CLI (`disputeguard check evidence.json --reason-code 10.4`), with
  auto-detected JSON output when piped, human-readable when run in a
  terminal.
- Framework integration examples in docs (FastAPI/Django webhook handler
  snippets).

**Explicitly out of scope for v0.1** (documented, not silently missing):
- Mastercard, Amex, Discover — different rule structures, future work.
- Auto-drafting the dispute rebuttal letter itself — this checks evidence
  quality, it does not write the response.
- Any direct network/API integration for auto-submission to Visa.

## Architecture

Three layers, evaluated in order, so LLM calls are only ever spent where a
deterministic check genuinely cannot answer the question:

### 1. Deterministic gate (`disputeguard.gate`)
Pure Python, no LLM, no network call.
- Validates the reason code is one of the supported ones.
- Validates the representment deadline is still open (date math against
  today).
- For each criterion required by that reason code, checks whether the
  corresponding evidence *slot* is present at all (non-empty).
- Any criterion whose slot is empty short-circuits directly to a
  `missing-required` result — it never reaches the LLM layer.

### 2. Criteria checklists (`disputeguard.criteria`)
A small, versioned, paraphrased-from-public-sources data module. For each
supported Visa reason code, a list of:
```python
Criterion(name: str, description: str, required_slot: str)
```
This is deliberately **not** verbatim Visa rulebook text (which is
proprietary/licensed) — it's an original checklist built from publicly
available dispute-guide summaries, describing in plain language what each
piece of evidence needs to demonstrate.

### 3. LLM judgment layer (`disputeguard.judge`)
For every criterion that passed the structural gate, sends the criterion's
description plus the actual evidence text to a `Provider.judge(...)` call,
which returns a status (`met` / `partial` / `missing`) and a short reasoning
string.

```python
class Provider(Protocol):
    def judge(self, criterion: Criterion, evidence_text: str) -> JudgeResult: ...
```

Built-in implementations: `OpenAIProvider`, `AnthropicProvider`,
`OllamaProvider`. A `FakeProvider` (scripted, deterministic responses) ships
in the test suite and is also exported for downstream users who want to unit
test their own integration without hitting a real LLM.

## Public API

```python
from disputeguard import check_evidence, acheck_evidence

# Zero-config, rules-only — no API key needed
report = check_evidence(
    reason_code="10.4",
    deadline="2026-08-25",
    evidence={"tracking": "...", "customer_email": ""},
)

# With LLM judgment
report = check_evidence(
    reason_code="10.4",
    deadline="2026-08-25",
    evidence={"tracking": "...", "customer_email": "..."},
    provider=AnthropicProvider(api_key=...),
)

report.verdict         # "ready" | "weak" | "missing-required"
report.score           # 0-100
report.criteria        # list[CriterionResult(name, status, source, reasoning)]
report.action_items    # ["Add customer communication evidence — field is empty", ...]
report.to_json()
```

Async variant: `await acheck_evidence(...)`, same signature and return type.

CLI:
```
disputeguard check evidence.json --reason-code 10.4 --deadline 2026-08-25
disputeguard check evidence.json --reason-code 10.4 --deadline 2026-08-25 --json
```

## Testing strategy

- `gate` and `criteria` modules: fully unit-tested as pure functions, no
  mocking required.
- `judge` orchestration (aggregation, scoring, verdict logic): tested
  exclusively against `FakeProvider` with scripted responses — deterministic,
  no network calls, safe for CI.
- Real provider adapters (`OpenAIProvider`, `AnthropicProvider`,
  `OllamaProvider`): covered by an opt-in `tests/integration/` suite, skipped
  by default, run manually pre-release against real credentials/a local
  Ollama instance.

## Adoption-focused decisions

These directly serve the "used widely" goal, not just correctness:
- **Zero-API-key first run** via `rules-only` mode — a visitor gets real
  value in seconds without any signup.
- **Ollama support** — removes the "costs money to even try it" objection.
- **Async API** — the target audience (payment webhook handlers) is
  frequently async-first (FastAPI); sync-only would quietly exclude them.
- **CLI auto-detects piped vs terminal output** — scriptable in CI without
  extra flags, which is how a lot of real adoption happens (found while
  automating something else).
- **Framework integration snippets in docs**, not just API reference —
  concrete "drop this into your webhook handler" examples convert browsers
  into users far more reliably than reference docs alone.
- **Repo discoverability**: GitHub topics (`chargeback`, `dispute-resolution`,
  `fintech`, `llm`, `payments`), CI/PyPI/license badges in the README.

## Package identity

- **Name:** `disputeguard` (verified free on PyPI at design time).
- **Ecosystem:** Python / PyPI.
- **License:** MIT (matches the pattern used across the existing catalog).

## Open items for the implementation plan

None — all decisions above were confirmed with Jay during brainstorming. The
next step is `writing-plans` to turn this into an implementation plan.
