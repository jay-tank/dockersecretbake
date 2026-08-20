# disputeguard Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build v0.1 of `disputeguard`, a Python library + CLI that checks whether a Visa chargeback dispute-evidence bundle satisfies the network's reason-code-specific evidence requirements, using a deterministic structural gate plus a pluggable LLM judgment layer.

**Architecture:** Three layers evaluated in order — (1) a pure-Python deterministic gate that checks reason-code validity, deadline, and slot presence; (2) a data module of paraphrased Visa evidence criteria per reason code; (3) a pluggable `Provider` protocol (OpenAI/Anthropic/Ollama/Fake) that judges content sufficiency only for criteria that passed the gate. `core.py` orchestrates all three into a `DisputeReport`; `cli.py` is a thin wrapper.

**Tech Stack:** Python 3.10+, stdlib `dataclasses`/`argparse`/`asyncio`, `openai` + `anthropic` SDKs as optional extras, `httpx` for the Ollama HTTP call, `pytest` + `pytest-asyncio` for tests, GitHub Actions for CI, `hatchling` as the build backend (matches the existing catalog's `pyproject.toml` pattern).

---

## File Structure

```
packages/disputeguard/
  pyproject.toml
  LICENSE
  README.md
  DETAILS.md
  .gitignore
  .github/workflows/ci.yml
  disputeguard/
    __init__.py          # public exports: check_evidence, acheck_evidence, providers, models
    models.py            # Criterion, CriterionResult, DisputeReport, JudgeResult dataclasses
    criteria.py          # VISA_REASON_CODES: dict[code -> list[Criterion]]
    gate.py              # run_gate(reason_code, deadline, evidence) -> GateResult
    providers/
      __init__.py        # Provider Protocol, FakeProvider
      openai_provider.py # OpenAIProvider
      anthropic_provider.py # AnthropicProvider
      ollama_provider.py # OllamaProvider
    judge.py              # run_judgment(gate_result, evidence, provider) -> list[CriterionResult]
    core.py                # check_evidence(), acheck_evidence()
    render.py              # to_text(report), to_json(report)
    cli.py                  # argparse entry point, console_scripts target
  tests/
    __init__.py
    test_gate.py
    test_criteria.py
    test_providers.py
    test_judge.py
    test_core.py
    test_cli.py
    integration/
      __init__.py
      test_openai_provider.py   # skipped unless OPENAI_API_KEY set
      test_anthropic_provider.py
      test_ollama_provider.py
  examples/
    README.md
    sample_evidence.json
    fastapi_webhook.py
    django_view.py
  docs/
    USAGE.md
```

---

### Task 1: Package scaffold + models

**Files:**
- Create: `packages/disputeguard/pyproject.toml`
- Create: `packages/disputeguard/LICENSE`
- Create: `packages/disputeguard/.gitignore`
- Create: `packages/disputeguard/disputeguard/__init__.py`
- Create: `packages/disputeguard/disputeguard/models.py`
- Test: `packages/disputeguard/tests/test_gate.py` (imports only, in this task just the model shape)

- [ ] **Step 1: Write pyproject.toml**

```toml
[build-system]
requires = ["hatchling"]
build-backend = "hatchling.build"

[project]
name = "disputeguard"
version = "0.1.0"
description = "Checks whether a chargeback dispute-evidence bundle satisfies Visa's reason-code evidence requirements, before you submit it."
readme = "README.md"
license = "MIT"
requires-python = ">=3.10"
authors = [{ name = "Jay" }]
keywords = ["chargeback", "dispute-resolution", "fintech", "llm", "payments"]
classifiers = [
  "Development Status :: 4 - Beta",
  "Intended Audience :: Developers",
  "License :: OSI Approved :: MIT License",
  "Programming Language :: Python :: 3",
  "Programming Language :: Python :: 3.10",
  "Topic :: Office/Business :: Financial",
]
dependencies = ["httpx>=0.27"]

[project.optional-dependencies]
openai = ["openai>=1.0"]
anthropic = ["anthropic>=0.30"]
dev = ["pytest>=8.0", "pytest-asyncio>=0.24"]

[project.scripts]
disputeguard = "disputeguard.cli:main"

[tool.hatch.build.targets.wheel]
packages = ["disputeguard"]
```

- [ ] **Step 2: Write LICENSE**

Standard MIT license text, copyright line `Copyright (c) 2026 Jay`.

- [ ] **Step 3: Write .gitignore**

```
__pycache__/
*.pyc
.venv/
dist/
build/
*.egg-info/
.pytest_cache/
.env
```

- [ ] **Step 4: Write disputeguard/models.py**

```python
"""Core data types shared across disputeguard's layers."""
from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum


class CriterionStatus(str, Enum):
    MET = "met"
    PARTIAL = "partial"
    MISSING = "missing"


class ResultSource(str, Enum):
    DETERMINISTIC = "deterministic"
    LLM = "llm"


@dataclass(frozen=True)
class Criterion:
    """One thing a piece of evidence must demonstrate for a reason code."""

    name: str
    description: str
    required_slot: str


@dataclass(frozen=True)
class JudgeResult:
    """What an LLM provider returns when asked to judge one criterion."""

    status: CriterionStatus
    reasoning: str


@dataclass(frozen=True)
class CriterionResult:
    """The final, reportable outcome for one criterion."""

    name: str
    status: CriterionStatus
    source: ResultSource
    reasoning: str


@dataclass(frozen=True)
class DisputeReport:
    """The full result of checking an evidence bundle."""

    verdict: str  # "ready" | "weak" | "missing-required"
    score: int  # 0-100
    criteria: list[CriterionResult] = field(default_factory=list)
    action_items: list[str] = field(default_factory=list)

    def to_json(self) -> str:
        from disputeguard.render import to_json

        return to_json(self)
```

- [ ] **Step 5: Write disputeguard/__init__.py (partial — models only for now)**

```python
"""disputeguard: check chargeback dispute evidence before you submit it."""

from disputeguard.models import (
    Criterion,
    CriterionResult,
    CriterionStatus,
    DisputeReport,
    JudgeResult,
    ResultSource,
)

__version__ = "0.1.0"

__all__ = [
    "Criterion",
    "CriterionResult",
    "CriterionStatus",
    "DisputeReport",
    "JudgeResult",
    "ResultSource",
]
```

- [ ] **Step 6: Verify the package imports cleanly**

Run: `cd packages/disputeguard && python -c "import disputeguard; print(disputeguard.__version__)"`
Expected: `0.1.0`

- [ ] **Step 7: Commit**

```bash
git add packages/disputeguard/pyproject.toml packages/disputeguard/LICENSE packages/disputeguard/.gitignore packages/disputeguard/disputeguard/__init__.py packages/disputeguard/disputeguard/models.py
git commit -m "feat(disputeguard): scaffold package and core data models"
```

---

### Task 2: Criteria checklist data module

**Files:**
- Create: `packages/disputeguard/disputeguard/criteria.py`
- Test: `packages/disputeguard/tests/test_criteria.py`

- [ ] **Step 1: Write the failing test**

```python
# packages/disputeguard/tests/test_criteria.py
from disputeguard.criteria import VISA_REASON_CODES
from disputeguard.models import Criterion


def test_supported_reason_codes_present():
    expected = {"10.4", "13.1", "13.3", "13.6", "12.6.1", "13.7"}
    assert expected.issubset(VISA_REASON_CODES.keys())


def test_each_reason_code_has_criteria():
    for code, criteria in VISA_REASON_CODES.items():
        assert len(criteria) >= 1, f"{code} has no criteria"
        for c in criteria:
            assert isinstance(c, Criterion)
            assert c.name and c.description and c.required_slot


def test_10_4_fraud_requires_avs_and_history():
    criteria = VISA_REASON_CODES["10.4"]
    slots = {c.required_slot for c in criteria}
    assert "avs_match" in slots
    assert "customer_history" in slots
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd packages/disputeguard && python -m pytest tests/test_criteria.py -v`
Expected: FAIL with `ModuleNotFoundError: No module named 'disputeguard.criteria'`

- [ ] **Step 3: Write disputeguard/criteria.py**

```python
"""Paraphrased Visa evidence-requirement checklists, by reason code.

These are original summaries built from publicly available dispute-guide
descriptions of what each reason code's compelling evidence should
demonstrate. This is deliberately NOT verbatim Visa rulebook text, which is
proprietary. Covers the top 5-6 reason codes by dispute volume for v0.1.
"""
from __future__ import annotations

from disputeguard.models import Criterion

VISA_REASON_CODES: dict[str, list[Criterion]] = {
    "10.4": [  # Other Fraud - Card-Absent Environment
        Criterion(
            name="AVS match",
            description=(
                "Evidence that the billing address provided at checkout "
                "matched the cardholder's address on file (AVS full match)."
            ),
            required_slot="avs_match",
        ),
        Criterion(
            name="CVV match",
            description="Evidence that the card's CVV was verified and matched at time of sale.",
            required_slot="cvv_match",
        ),
        Criterion(
            name="Customer purchase history",
            description=(
                "Evidence of a prior legitimate purchase history from the same "
                "customer/device/shipping address, suggesting this is not first-party fraud."
            ),
            required_slot="customer_history",
        ),
    ],
    "13.1": [  # Merchandise/Services Not Received
        Criterion(
            name="Proof of delivery",
            description=(
                "Evidence the merchandise was delivered to the cardholder's "
                "address, ideally with a signature or delivery confirmation."
            ),
            required_slot="proof_of_delivery",
        ),
        Criterion(
            name="Customer communication",
            description=(
                "Any correspondence with the customer acknowledging receipt, "
                "or a stated delivery timeline that has not yet lapsed."
            ),
            required_slot="customer_communication",
        ),
    ],
    "13.3": [  # Not as Described / Defective
        Criterion(
            name="Product description match",
            description=(
                "Evidence that the item description/listing matched what was "
                "shipped (e.g. order confirmation, product listing text/photos)."
            ),
            required_slot="listing_evidence",
        ),
        Criterion(
            name="Return policy disclosure",
            description="Evidence the merchant's return/refund policy was disclosed at time of sale.",
            required_slot="policy_disclosure",
        ),
    ],
    "13.6": [  # Credit Not Processed
        Criterion(
            name="Refund policy disclosure",
            description="Evidence of the disclosed refund policy the customer agreed to.",
            required_slot="policy_disclosure",
        ),
        Criterion(
            name="Proof no refund was owed, or refund already issued",
            description=(
                "Evidence that a refund was already issued (with date/amount), "
                "or that the transaction did not qualify for one under the disclosed policy."
            ),
            required_slot="refund_evidence",
        ),
    ],
    "12.6.1": [  # Duplicate Processing
        Criterion(
            name="Distinct transaction evidence",
            description=(
                "Evidence the two charges in question were for distinct orders/services, "
                "not the same transaction processed twice (e.g. separate order IDs, timestamps, items)."
            ),
            required_slot="transaction_distinction",
        ),
    ],
    "13.7": [  # Cancelled Merchandise/Services
        Criterion(
            name="Cancellation policy disclosure",
            description="Evidence the cancellation policy and any applicable fees were disclosed at time of sale.",
            required_slot="policy_disclosure",
        ),
        Criterion(
            name="Proof of non-cancellation or valid fee",
            description=(
                "Evidence the customer did not cancel within the allowed window, "
                "or that the fee charged was consistent with the disclosed policy."
            ),
            required_slot="cancellation_evidence",
        ),
    ],
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd packages/disputeguard && python -m pytest tests/test_criteria.py -v`
Expected: 3 passed

- [ ] **Step 5: Commit**

```bash
git add packages/disputeguard/disputeguard/criteria.py packages/disputeguard/tests/test_criteria.py
git commit -m "feat(disputeguard): add Visa reason-code evidence criteria checklists"
```

---

### Task 3: Deterministic gate

**Files:**
- Create: `packages/disputeguard/disputeguard/gate.py`
- Test: `packages/disputeguard/tests/test_gate.py`

- [ ] **Step 1: Write the failing test**

```python
# packages/disputeguard/tests/test_gate.py
from datetime import date

import pytest

from disputeguard.gate import GateResult, UnsupportedReasonCodeError, run_gate


def test_unsupported_reason_code_raises():
    with pytest.raises(UnsupportedReasonCodeError):
        run_gate(reason_code="99.9", deadline="2099-01-01", evidence={})


def test_expired_deadline_flags_expired():
    result = run_gate(reason_code="10.4", deadline="2000-01-01", evidence={
        "avs_match": "yes",
        "cvv_match": "yes",
        "customer_history": "yes",
    })
    assert result.deadline_expired is True


def test_missing_slot_flagged_missing_and_present_slot_passes_gate():
    result = run_gate(
        reason_code="10.4",
        deadline="2099-01-01",
        evidence={"avs_match": "matched", "cvv_match": ""},
    )
    by_slot = {c.required_slot: c for c in result.passed_criteria}
    missing_slots = {name for name in result.missing_criterion_names}
    assert "AVS match" in {c.name for c in result.passed_criteria}
    assert "CVV match" in result.missing_criterion_names
    assert "Customer purchase history" in result.missing_criterion_names


def test_today_helper_is_injectable_for_deterministic_tests():
    result = run_gate(
        reason_code="10.4",
        deadline="2020-01-02",
        evidence={"avs_match": "x", "cvv_match": "x", "customer_history": "x"},
        today=date(2020, 1, 1),
    )
    assert result.deadline_expired is False
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd packages/disputeguard && python -m pytest tests/test_gate.py -v`
Expected: FAIL with `ModuleNotFoundError: No module named 'disputeguard.gate'`

- [ ] **Step 3: Write disputeguard/gate.py**

```python
"""Deterministic, no-LLM structural checks: reason code, deadline, slot presence."""
from __future__ import annotations

from dataclasses import dataclass, field
from datetime import date, datetime

from disputeguard.criteria import VISA_REASON_CODES
from disputeguard.models import Criterion


class UnsupportedReasonCodeError(ValueError):
    """Raised when the reason code isn't one of the supported v0.1 codes."""


@dataclass(frozen=True)
class GateResult:
    reason_code: str
    deadline_expired: bool
    passed_criteria: list[Criterion] = field(default_factory=list)
    missing_criterion_names: list[str] = field(default_factory=list)


def _is_slot_empty(evidence: dict[str, str], slot: str) -> bool:
    value = evidence.get(slot, "")
    return not value or not value.strip()


def run_gate(
    *,
    reason_code: str,
    deadline: str,
    evidence: dict[str, str],
    today: date | None = None,
) -> GateResult:
    """Run the deterministic structural gate.

    Raises UnsupportedReasonCodeError if the reason code isn't supported.
    Every criterion whose evidence slot is empty is reported as missing and
    never reaches the LLM judgment layer; every criterion whose slot has
    content passes the gate and is a candidate for LLM judgment.
    """
    if reason_code not in VISA_REASON_CODES:
        raise UnsupportedReasonCodeError(
            f"Reason code {reason_code!r} is not supported in v0.1. "
            f"Supported codes: {sorted(VISA_REASON_CODES)}"
        )

    deadline_date = datetime.strptime(deadline, "%Y-%m-%d").date()
    current_date = today if today is not None else date.today()
    deadline_expired = current_date > deadline_date

    passed: list[Criterion] = []
    missing: list[str] = []
    for criterion in VISA_REASON_CODES[reason_code]:
        if _is_slot_empty(evidence, criterion.required_slot):
            missing.append(criterion.name)
        else:
            passed.append(criterion)

    return GateResult(
        reason_code=reason_code,
        deadline_expired=deadline_expired,
        passed_criteria=passed,
        missing_criterion_names=missing,
    )
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd packages/disputeguard && python -m pytest tests/test_gate.py -v`
Expected: 4 passed

- [ ] **Step 5: Commit**

```bash
git add packages/disputeguard/disputeguard/gate.py packages/disputeguard/tests/test_gate.py
git commit -m "feat(disputeguard): add deterministic structural gate"
```

---

### Task 4: Provider protocol + FakeProvider

**Files:**
- Create: `packages/disputeguard/disputeguard/providers/__init__.py`
- Test: `packages/disputeguard/tests/test_providers.py`

- [ ] **Step 1: Write the failing test**

```python
# packages/disputeguard/tests/test_providers.py
import pytest

from disputeguard.criteria import VISA_REASON_CODES
from disputeguard.models import CriterionStatus
from disputeguard.providers import FakeProvider


def test_fake_provider_returns_scripted_result():
    criterion = VISA_REASON_CODES["10.4"][0]
    provider = FakeProvider(
        script={criterion.name: (CriterionStatus.MET, "looks solid")}
    )
    result = provider.judge(criterion, evidence_text="AVS: full match")
    assert result.status == CriterionStatus.MET
    assert result.reasoning == "looks solid"


def test_fake_provider_defaults_to_partial_when_unscripted():
    criterion = VISA_REASON_CODES["10.4"][1]
    provider = FakeProvider(script={})
    result = provider.judge(criterion, evidence_text="some text")
    assert result.status == CriterionStatus.PARTIAL


@pytest.mark.asyncio
async def test_fake_provider_ajudge_matches_sync():
    criterion = VISA_REASON_CODES["10.4"][0]
    provider = FakeProvider(script={criterion.name: (CriterionStatus.MISSING, "no match")})
    result = await provider.ajudge(criterion, evidence_text="")
    assert result.status == CriterionStatus.MISSING
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd packages/disputeguard && python -m pytest tests/test_providers.py -v`
Expected: FAIL with `ModuleNotFoundError: No module named 'disputeguard.providers'`

- [ ] **Step 3: Write disputeguard/providers/__init__.py**

```python
"""The Provider protocol every LLM backend (and the test fake) implements."""
from __future__ import annotations

from typing import Protocol, runtime_checkable

from disputeguard.models import Criterion, CriterionStatus, JudgeResult


@runtime_checkable
class Provider(Protocol):
    """Judges whether a piece of evidence text satisfies one criterion."""

    def judge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        ...

    async def ajudge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        ...


class FakeProvider:
    """Deterministic, scripted provider for tests — no network calls, ever.

    `script` maps a criterion name to a (status, reasoning) tuple. Any
    criterion not in the script defaults to PARTIAL with a generic reasoning
    string, so tests can focus only on the criteria they care about.
    """

    def __init__(self, script: dict[str, tuple[CriterionStatus, str]]):
        self._script = script

    def judge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        if criterion.name in self._script:
            status, reasoning = self._script[criterion.name]
            return JudgeResult(status=status, reasoning=reasoning)
        return JudgeResult(
            status=CriterionStatus.PARTIAL,
            reasoning="No script entry for this criterion (FakeProvider default).",
        )

    async def ajudge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        return self.judge(criterion, evidence_text)
```

- [ ] **Step 4: Add pytest-asyncio config so the async test collects correctly**

Create `packages/disputeguard/pytest.ini`:

```ini
[pytest]
asyncio_mode = auto
```

- [ ] **Step 5: Run test to verify it passes**

Run: `cd packages/disputeguard && python -m pytest tests/test_providers.py -v`
Expected: 3 passed

- [ ] **Step 6: Commit**

```bash
git add packages/disputeguard/disputeguard/providers/__init__.py packages/disputeguard/pytest.ini packages/disputeguard/tests/test_providers.py
git commit -m "feat(disputeguard): add Provider protocol and FakeProvider for testing"
```

---

### Task 5: OpenAI, Anthropic, and Ollama provider adapters

**Files:**
- Create: `packages/disputeguard/disputeguard/providers/openai_provider.py`
- Create: `packages/disputeguard/disputeguard/providers/anthropic_provider.py`
- Create: `packages/disputeguard/disputeguard/providers/ollama_provider.py`
- Test: `packages/disputeguard/tests/integration/test_openai_provider.py`
- Test: `packages/disputeguard/tests/integration/test_anthropic_provider.py`
- Test: `packages/disputeguard/tests/integration/test_ollama_provider.py`

These three adapters all follow the same shape: build a judgment prompt from
the criterion + evidence text, call the backend, parse a `status` +
`reasoning` out of the response. They are deliberately covered only by
**opt-in integration tests** (skipped by default) since they call real
services — the orchestration logic that matters for CI is already covered
by `FakeProvider` in Task 4.

- [ ] **Step 1: Write disputeguard/providers/openai_provider.py**

```python
"""OpenAI-backed Provider. Requires `pip install disputeguard[openai]`."""
from __future__ import annotations

import json

from disputeguard.models import Criterion, CriterionStatus, JudgeResult

_SYSTEM_PROMPT = (
    "You are judging whether a piece of evidence satisfies a specific "
    "requirement for a credit-card chargeback dispute. Respond ONLY with a "
    'JSON object: {"status": "met" | "partial" | "missing", "reasoning": "<one sentence>"}. '
    '"met" means the evidence clearly and fully satisfies the requirement. '
    '"partial" means it is related but incomplete or ambiguous. '
    '"missing" means the evidence does not address the requirement at all.'
)


def _build_user_prompt(criterion: Criterion, evidence_text: str) -> str:
    return (
        f"Requirement: {criterion.description}\n\n"
        f"Evidence provided:\n{evidence_text}\n\n"
        "Judge whether this evidence satisfies the requirement."
    )


def _parse_response(content: str) -> JudgeResult:
    data = json.loads(content)
    return JudgeResult(status=CriterionStatus(data["status"]), reasoning=data["reasoning"])


class OpenAIProvider:
    def __init__(self, api_key: str | None = None, model: str = "gpt-4o-mini"):
        from openai import AsyncOpenAI, OpenAI

        self._client = OpenAI(api_key=api_key)
        self._async_client = AsyncOpenAI(api_key=api_key)
        self._model = model

    def judge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        response = self._client.chat.completions.create(
            model=self._model,
            response_format={"type": "json_object"},
            messages=[
                {"role": "system", "content": _SYSTEM_PROMPT},
                {"role": "user", "content": _build_user_prompt(criterion, evidence_text)},
            ],
        )
        return _parse_response(response.choices[0].message.content)

    async def ajudge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        response = await self._async_client.chat.completions.create(
            model=self._model,
            response_format={"type": "json_object"},
            messages=[
                {"role": "system", "content": _SYSTEM_PROMPT},
                {"role": "user", "content": _build_user_prompt(criterion, evidence_text)},
            ],
        )
        return _parse_response(response.choices[0].message.content)
```

- [ ] **Step 2: Write disputeguard/providers/anthropic_provider.py**

```python
"""Anthropic-backed Provider. Requires `pip install disputeguard[anthropic]`."""
from __future__ import annotations

import json
import re

from disputeguard.models import Criterion, CriterionStatus, JudgeResult
from disputeguard.providers.openai_provider import _build_user_prompt, _SYSTEM_PROMPT

_JSON_BLOCK = re.compile(r"\{.*\}", re.DOTALL)


def _parse_response(content: str) -> JudgeResult:
    match = _JSON_BLOCK.search(content)
    data = json.loads(match.group(0) if match else content)
    return JudgeResult(status=CriterionStatus(data["status"]), reasoning=data["reasoning"])


class AnthropicProvider:
    def __init__(self, api_key: str | None = None, model: str = "claude-haiku-4-5-20251001"):
        from anthropic import Anthropic, AsyncAnthropic

        self._client = Anthropic(api_key=api_key)
        self._async_client = AsyncAnthropic(api_key=api_key)
        self._model = model

    def judge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        response = self._client.messages.create(
            model=self._model,
            max_tokens=200,
            system=_SYSTEM_PROMPT,
            messages=[{"role": "user", "content": _build_user_prompt(criterion, evidence_text)}],
        )
        return _parse_response(response.content[0].text)

    async def ajudge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        response = await self._async_client.messages.create(
            model=self._model,
            max_tokens=200,
            system=_SYSTEM_PROMPT,
            messages=[{"role": "user", "content": _build_user_prompt(criterion, evidence_text)}],
        )
        return _parse_response(response.content[0].text)
```

- [ ] **Step 3: Write disputeguard/providers/ollama_provider.py**

```python
"""Ollama-backed Provider — free, local, no API key. Requires a running
`ollama serve` and a pulled model (default: llama3.1)."""
from __future__ import annotations

import json
import re

import httpx

from disputeguard.models import Criterion, CriterionStatus, JudgeResult
from disputeguard.providers.openai_provider import _build_user_prompt, _SYSTEM_PROMPT

_JSON_BLOCK = re.compile(r"\{.*\}", re.DOTALL)


def _parse_response(content: str) -> JudgeResult:
    match = _JSON_BLOCK.search(content)
    data = json.loads(match.group(0) if match else content)
    return JudgeResult(status=CriterionStatus(data["status"]), reasoning=data["reasoning"])


class OllamaProvider:
    def __init__(self, model: str = "llama3.1", base_url: str = "http://localhost:11434"):
        self._model = model
        self._base_url = base_url.rstrip("/")

    def _payload(self, criterion: Criterion, evidence_text: str) -> dict:
        return {
            "model": self._model,
            "prompt": f"{_SYSTEM_PROMPT}\n\n{_build_user_prompt(criterion, evidence_text)}",
            "stream": False,
            "format": "json",
        }

    def judge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        response = httpx.post(
            f"{self._base_url}/api/generate", json=self._payload(criterion, evidence_text), timeout=60
        )
        response.raise_for_status()
        return _parse_response(response.json()["response"])

    async def ajudge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        async with httpx.AsyncClient(timeout=60) as client:
            response = await client.post(
                f"{self._base_url}/api/generate", json=self._payload(criterion, evidence_text)
            )
            response.raise_for_status()
            return _parse_response(response.json()["response"])
```

- [ ] **Step 4: Write the opt-in integration tests (skipped by default)**

```python
# packages/disputeguard/tests/integration/test_openai_provider.py
import os

import pytest

from disputeguard.criteria import VISA_REASON_CODES

pytestmark = pytest.mark.skipif(
    not os.environ.get("OPENAI_API_KEY"), reason="requires OPENAI_API_KEY"
)


def test_openai_provider_judges_clear_match():
    from disputeguard.providers.openai_provider import OpenAIProvider

    provider = OpenAIProvider()
    criterion = VISA_REASON_CODES["10.4"][0]  # AVS match
    result = provider.judge(criterion, evidence_text="AVS check returned a full match (Y/Y).")
    assert result.status.value in {"met", "partial"}
```

```python
# packages/disputeguard/tests/integration/test_anthropic_provider.py
import os

import pytest

from disputeguard.criteria import VISA_REASON_CODES

pytestmark = pytest.mark.skipif(
    not os.environ.get("ANTHROPIC_API_KEY"), reason="requires ANTHROPIC_API_KEY"
)


def test_anthropic_provider_judges_clear_match():
    from disputeguard.providers.anthropic_provider import AnthropicProvider

    provider = AnthropicProvider()
    criterion = VISA_REASON_CODES["10.4"][0]
    result = provider.judge(criterion, evidence_text="AVS check returned a full match (Y/Y).")
    assert result.status.value in {"met", "partial"}
```

```python
# packages/disputeguard/tests/integration/test_ollama_provider.py
import httpx
import pytest

from disputeguard.criteria import VISA_REASON_CODES


def _ollama_running() -> bool:
    try:
        httpx.get("http://localhost:11434/api/tags", timeout=2)
        return True
    except httpx.HTTPError:
        return False


pytestmark = pytest.mark.skipif(not _ollama_running(), reason="requires local Ollama running")


def test_ollama_provider_judges_clear_match():
    from disputeguard.providers.ollama_provider import OllamaProvider

    provider = OllamaProvider()
    criterion = VISA_REASON_CODES["10.4"][0]
    result = provider.judge(criterion, evidence_text="AVS check returned a full match (Y/Y).")
    assert result.status.value in {"met", "partial", "missing"}
```

- [ ] **Step 5: Create tests/integration/__init__.py (empty)**

- [ ] **Step 6: Verify integration tests are skipped in a clean environment**

Run: `cd packages/disputeguard && python -m pytest tests/integration/ -v`
Expected: 3 skipped (no API keys set, no local Ollama assumed)

- [ ] **Step 7: Commit**

```bash
git add packages/disputeguard/disputeguard/providers/ packages/disputeguard/tests/integration/
git commit -m "feat(disputeguard): add OpenAI, Anthropic, and Ollama provider adapters"
```

---

### Task 6: Judgment orchestration

**Files:**
- Create: `packages/disputeguard/disputeguard/judge.py`
- Test: `packages/disputeguard/tests/test_judge.py`

- [ ] **Step 1: Write the failing test**

```python
# packages/disputeguard/tests/test_judge.py
from disputeguard.gate import run_gate
from disputeguard.judge import run_judgment
from disputeguard.models import CriterionStatus, ResultSource
from disputeguard.providers import FakeProvider


def test_missing_slot_criteria_are_deterministic_never_llm():
    gate_result = run_gate(
        reason_code="10.4",
        deadline="2099-01-01",
        evidence={"avs_match": "matched"},  # cvv_match, customer_history missing
    )
    provider = FakeProvider(script={})
    results = run_judgment(gate_result, evidence={"avs_match": "matched"}, provider=provider)

    missing = {r.name: r for r in results if r.status == CriterionStatus.MISSING}
    assert "CVV match" in missing
    assert missing["CVV match"].source == ResultSource.DETERMINISTIC


def test_present_slot_criteria_go_through_llm():
    gate_result = run_gate(
        reason_code="10.4",
        deadline="2099-01-01",
        evidence={"avs_match": "matched"},
    )
    provider = FakeProvider(script={"AVS match": (CriterionStatus.MET, "clear full match")})
    results = run_judgment(gate_result, evidence={"avs_match": "matched"}, provider=provider)

    avs_result = next(r for r in results if r.name == "AVS match")
    assert avs_result.status == CriterionStatus.MET
    assert avs_result.source == ResultSource.LLM
    assert avs_result.reasoning == "clear full match"


def test_no_provider_means_llm_criteria_stay_partial_rules_only():
    gate_result = run_gate(
        reason_code="10.4",
        deadline="2099-01-01",
        evidence={"avs_match": "matched"},
    )
    results = run_judgment(gate_result, evidence={"avs_match": "matched"}, provider=None)

    avs_result = next(r for r in results if r.name == "AVS match")
    assert avs_result.status == CriterionStatus.PARTIAL
    assert avs_result.source == ResultSource.DETERMINISTIC
    assert "rules-only" in avs_result.reasoning.lower()
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd packages/disputeguard && python -m pytest tests/test_judge.py -v`
Expected: FAIL with `ModuleNotFoundError: No module named 'disputeguard.judge'`

- [ ] **Step 3: Write disputeguard/judge.py**

```python
"""Orchestrates the deterministic gate result + LLM provider into per-criterion results."""
from __future__ import annotations

from disputeguard.gate import GateResult
from disputeguard.models import CriterionResult, CriterionStatus, ResultSource
from disputeguard.providers import Provider


def run_judgment(
    gate_result: GateResult,
    evidence: dict[str, str],
    provider: Provider | None,
) -> list[CriterionResult]:
    """Produce a CriterionResult for every criterion for this reason code.

    Criteria that failed the structural gate (empty slot) are reported as
    MISSING/deterministic without ever calling the provider. Criteria that
    passed the gate are judged by the provider for content sufficiency — or,
    in rules-only mode (provider is None), reported as PARTIAL/deterministic
    since their sufficiency genuinely cannot be assessed without an LLM.
    """
    results: list[CriterionResult] = []

    for name in gate_result.missing_criterion_names:
        results.append(
            CriterionResult(
                name=name,
                status=CriterionStatus.MISSING,
                source=ResultSource.DETERMINISTIC,
                reasoning="Required evidence field is empty.",
            )
        )

    for criterion in gate_result.passed_criteria:
        if provider is None:
            results.append(
                CriterionResult(
                    name=criterion.name,
                    status=CriterionStatus.PARTIAL,
                    source=ResultSource.DETERMINISTIC,
                    reasoning=(
                        "Evidence is present but its sufficiency was not judged "
                        "(rules-only mode — no LLM provider configured)."
                    ),
                )
            )
            continue

        evidence_text = evidence.get(criterion.required_slot, "")
        judge_result = provider.judge(criterion, evidence_text)
        results.append(
            CriterionResult(
                name=criterion.name,
                status=judge_result.status,
                source=ResultSource.LLM,
                reasoning=judge_result.reasoning,
            )
        )

    return results


async def arun_judgment(
    gate_result: GateResult,
    evidence: dict[str, str],
    provider: Provider | None,
) -> list[CriterionResult]:
    """Async counterpart of run_judgment, used by acheck_evidence."""
    results: list[CriterionResult] = []

    for name in gate_result.missing_criterion_names:
        results.append(
            CriterionResult(
                name=name,
                status=CriterionStatus.MISSING,
                source=ResultSource.DETERMINISTIC,
                reasoning="Required evidence field is empty.",
            )
        )

    for criterion in gate_result.passed_criteria:
        if provider is None:
            results.append(
                CriterionResult(
                    name=criterion.name,
                    status=CriterionStatus.PARTIAL,
                    source=ResultSource.DETERMINISTIC,
                    reasoning=(
                        "Evidence is present but its sufficiency was not judged "
                        "(rules-only mode — no LLM provider configured)."
                    ),
                )
            )
            continue

        evidence_text = evidence.get(criterion.required_slot, "")
        judge_result = await provider.ajudge(criterion, evidence_text)
        results.append(
            CriterionResult(
                name=criterion.name,
                status=judge_result.status,
                source=ResultSource.LLM,
                reasoning=judge_result.reasoning,
            )
        )

    return results
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd packages/disputeguard && python -m pytest tests/test_judge.py -v`
Expected: 3 passed

- [ ] **Step 5: Commit**

```bash
git add packages/disputeguard/disputeguard/judge.py packages/disputeguard/tests/test_judge.py
git commit -m "feat(disputeguard): add judgment orchestration layer"
```

---

### Task 7: Scoring/verdict logic + public core API

**Files:**
- Create: `packages/disputeguard/disputeguard/core.py`
- Modify: `packages/disputeguard/disputeguard/__init__.py`
- Test: `packages/disputeguard/tests/test_core.py`

- [ ] **Step 1: Write the failing test**

```python
# packages/disputeguard/tests/test_core.py
import pytest

from disputeguard.core import acheck_evidence, check_evidence
from disputeguard.gate import UnsupportedReasonCodeError
from disputeguard.models import CriterionStatus
from disputeguard.providers import FakeProvider


def _full_evidence():
    return {"avs_match": "matched", "cvv_match": "matched", "customer_history": "3 prior orders"}


def test_all_met_gives_ready_verdict_and_full_score():
    provider = FakeProvider(
        script={
            "AVS match": (CriterionStatus.MET, "full match"),
            "CVV match": (CriterionStatus.MET, "full match"),
            "Customer purchase history": (CriterionStatus.MET, "3 prior legitimate orders"),
        }
    )
    report = check_evidence(
        reason_code="10.4", deadline="2099-01-01", evidence=_full_evidence(), provider=provider
    )
    assert report.verdict == "ready"
    assert report.score == 100
    assert report.action_items == []


def test_any_missing_slot_gives_missing_required_verdict():
    report = check_evidence(
        reason_code="10.4",
        deadline="2099-01-01",
        evidence={"avs_match": "matched"},  # cvv/history empty
        provider=None,
    )
    assert report.verdict == "missing-required"
    assert any("CVV match" in item for item in report.action_items)


def test_partial_only_no_missing_gives_weak_verdict():
    provider = FakeProvider(
        script={
            "AVS match": (CriterionStatus.PARTIAL, "ambiguous"),
            "CVV match": (CriterionStatus.PARTIAL, "ambiguous"),
            "Customer purchase history": (CriterionStatus.PARTIAL, "ambiguous"),
        }
    )
    report = check_evidence(
        reason_code="10.4", deadline="2099-01-01", evidence=_full_evidence(), provider=provider
    )
    assert report.verdict == "weak"
    assert 0 < report.score < 100


def test_unsupported_reason_code_propagates():
    with pytest.raises(UnsupportedReasonCodeError):
        check_evidence(reason_code="1.2.3", deadline="2099-01-01", evidence={})


def test_expired_deadline_forces_missing_required_regardless_of_criteria():
    provider = FakeProvider(script={"AVS match": (CriterionStatus.MET, "full match")})
    report = check_evidence(
        reason_code="10.4", deadline="2000-01-01", evidence=_full_evidence(), provider=provider
    )
    assert report.verdict == "missing-required"
    assert any("deadline" in item.lower() for item in report.action_items)


@pytest.mark.asyncio
async def test_acheck_evidence_matches_sync_behavior():
    provider = FakeProvider(
        script={
            "AVS match": (CriterionStatus.MET, "full match"),
            "CVV match": (CriterionStatus.MET, "full match"),
            "Customer purchase history": (CriterionStatus.MET, "3 prior orders"),
        }
    )
    report = await acheck_evidence(
        reason_code="10.4", deadline="2099-01-01", evidence=_full_evidence(), provider=provider
    )
    assert report.verdict == "ready"
    assert report.score == 100
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd packages/disputeguard && python -m pytest tests/test_core.py -v`
Expected: FAIL with `ModuleNotFoundError: No module named 'disputeguard.core'`

- [ ] **Step 3: Write disputeguard/core.py**

```python
"""Public API: check_evidence() and acheck_evidence()."""
from __future__ import annotations

from disputeguard.gate import run_gate
from disputeguard.judge import arun_judgment, run_judgment
from disputeguard.models import CriterionResult, CriterionStatus, DisputeReport
from disputeguard.providers import Provider

_STATUS_POINTS = {
    CriterionStatus.MET: 1.0,
    CriterionStatus.PARTIAL: 0.5,
    CriterionStatus.MISSING: 0.0,
}


def _score(results: list[CriterionResult]) -> int:
    if not results:
        return 0
    total = sum(_STATUS_POINTS[r.status] for r in results)
    return round((total / len(results)) * 100)


def _verdict(results: list[CriterionResult], deadline_expired: bool) -> str:
    if deadline_expired:
        return "missing-required"
    if any(r.status == CriterionStatus.MISSING for r in results):
        return "missing-required"
    if any(r.status == CriterionStatus.PARTIAL for r in results):
        return "weak"
    return "ready"


def _action_items(results: list[CriterionResult], deadline_expired: bool) -> list[str]:
    items = []
    if deadline_expired:
        items.append("The representment deadline has passed — this dispute can no longer be won on the merits.")
    for r in results:
        if r.status == CriterionStatus.MISSING:
            items.append(f"Add evidence for '{r.name}' — field is empty.")
        elif r.status == CriterionStatus.PARTIAL:
            items.append(f"Strengthen evidence for '{r.name}' — {r.reasoning}")
    return items


def check_evidence(
    *,
    reason_code: str,
    deadline: str,
    evidence: dict[str, str],
    provider: Provider | None = None,
) -> DisputeReport:
    """Check a dispute-evidence bundle against Visa's requirements for `reason_code`.

    Pass `provider=None` for rules-only mode (no LLM call, no API key needed) —
    every criterion whose evidence slot has content is reported PARTIAL, since
    its actual sufficiency can't be judged without an LLM.
    """
    gate_result = run_gate(reason_code=reason_code, deadline=deadline, evidence=evidence)
    results = run_judgment(gate_result, evidence=evidence, provider=provider)
    return DisputeReport(
        verdict=_verdict(results, gate_result.deadline_expired),
        score=_score(results),
        criteria=results,
        action_items=_action_items(results, gate_result.deadline_expired),
    )


async def acheck_evidence(
    *,
    reason_code: str,
    deadline: str,
    evidence: dict[str, str],
    provider: Provider | None = None,
) -> DisputeReport:
    """Async counterpart of check_evidence — same behavior, awaits the provider."""
    gate_result = run_gate(reason_code=reason_code, deadline=deadline, evidence=evidence)
    results = await arun_judgment(gate_result, evidence=evidence, provider=provider)
    return DisputeReport(
        verdict=_verdict(results, gate_result.deadline_expired),
        score=_score(results),
        criteria=results,
        action_items=_action_items(results, gate_result.deadline_expired),
    )
```

- [ ] **Step 4: Update disputeguard/__init__.py to export the public API**

```python
"""disputeguard: check chargeback dispute evidence before you submit it."""

from disputeguard.core import acheck_evidence, check_evidence
from disputeguard.gate import UnsupportedReasonCodeError
from disputeguard.models import (
    Criterion,
    CriterionResult,
    CriterionStatus,
    DisputeReport,
    JudgeResult,
    ResultSource,
)

__version__ = "0.1.0"

__all__ = [
    "acheck_evidence",
    "check_evidence",
    "Criterion",
    "CriterionResult",
    "CriterionStatus",
    "DisputeReport",
    "JudgeResult",
    "ResultSource",
    "UnsupportedReasonCodeError",
]
```

- [ ] **Step 5: Run test to verify it passes**

Run: `cd packages/disputeguard && python -m pytest tests/test_core.py -v`
Expected: 6 passed

- [ ] **Step 6: Run the full test suite so far**

Run: `cd packages/disputeguard && python -m pytest tests/ -v --ignore=tests/integration`
Expected: all passing (gate, criteria, providers, judge, core)

- [ ] **Step 7: Commit**

```bash
git add packages/disputeguard/disputeguard/core.py packages/disputeguard/disputeguard/__init__.py packages/disputeguard/tests/test_core.py
git commit -m "feat(disputeguard): add scoring/verdict logic and public check_evidence API"
```

---

### Task 8: Rendering (text + JSON) and CLI

**Files:**
- Create: `packages/disputeguard/disputeguard/render.py`
- Create: `packages/disputeguard/disputeguard/cli.py`
- Create: `packages/disputeguard/examples/sample_evidence.json`
- Test: `packages/disputeguard/tests/test_cli.py`

- [ ] **Step 1: Write the failing test**

```python
# packages/disputeguard/tests/test_cli.py
import json
import subprocess
import sys


def test_cli_rules_only_json_output(tmp_path):
    evidence_file = tmp_path / "evidence.json"
    evidence_file.write_text(
        json.dumps({"avs_match": "matched", "cvv_match": "", "customer_history": "3 orders"})
    )

    result = subprocess.run(
        [
            sys.executable,
            "-m",
            "disputeguard.cli",
            "check",
            str(evidence_file),
            "--reason-code",
            "10.4",
            "--deadline",
            "2099-01-01",
            "--json",
        ],
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    payload = json.loads(result.stdout)
    assert payload["verdict"] == "missing-required"
    assert any("CVV match" in item for item in payload["action_items"])


def test_cli_human_readable_output_contains_verdict(tmp_path):
    evidence_file = tmp_path / "evidence.json"
    evidence_file.write_text(json.dumps({"avs_match": "matched"}))

    result = subprocess.run(
        [
            sys.executable,
            "-m",
            "disputeguard.cli",
            "check",
            str(evidence_file),
            "--reason-code",
            "10.4",
            "--deadline",
            "2099-01-01",
        ],
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    assert "Verdict:" in result.stdout
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd packages/disputeguard && python -m pytest tests/test_cli.py -v`
Expected: FAIL — `disputeguard.cli` module not found

- [ ] **Step 3: Write disputeguard/render.py**

```python
"""Human-readable and JSON rendering of a DisputeReport."""
from __future__ import annotations

import json as _json

from disputeguard.models import DisputeReport

_STATUS_ICON = {"met": "✅", "partial": "⚠️", "missing": "❌"}


def to_json(report: DisputeReport) -> str:
    return _json.dumps(
        {
            "verdict": report.verdict,
            "score": report.score,
            "criteria": [
                {
                    "name": c.name,
                    "status": c.status.value,
                    "source": c.source.value,
                    "reasoning": c.reasoning,
                }
                for c in report.criteria
            ],
            "action_items": report.action_items,
        },
        indent=2,
    )


def to_text(report: DisputeReport) -> str:
    lines = [f"Verdict: {report.verdict.upper()} (score: {report.score}/100)", ""]
    for c in report.criteria:
        icon = _STATUS_ICON.get(c.status.value, "?")
        lines.append(f"  {icon} {c.name} [{c.source.value}] — {c.reasoning}")
    if report.action_items:
        lines.append("")
        lines.append("Fix before submitting:")
        for item in report.action_items:
            lines.append(f"  - {item}")
    return "\n".join(lines)
```

- [ ] **Step 4: Write disputeguard/cli.py**

```python
"""Thin CLI wrapper over disputeguard.core.check_evidence."""
from __future__ import annotations

import argparse
import json
import sys

from disputeguard.core import check_evidence
from disputeguard.render import to_json, to_text


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="disputeguard")
    subparsers = parser.add_subparsers(dest="command", required=True)

    check_parser = subparsers.add_parser("check", help="Check a dispute-evidence bundle")
    check_parser.add_argument("evidence_file", help="Path to a JSON file of evidence slots")
    check_parser.add_argument("--reason-code", required=True)
    check_parser.add_argument("--deadline", required=True, help="YYYY-MM-DD representment deadline")
    check_parser.add_argument("--json", action="store_true", help="Force JSON output")

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = _build_parser()
    args = parser.parse_args(argv)

    if args.command == "check":
        with open(args.evidence_file) as f:
            evidence = json.load(f)

        report = check_evidence(
            reason_code=args.reason_code,
            deadline=args.deadline,
            evidence=evidence,
            provider=None,  # CLI defaults to rules-only; see docs/USAGE.md for --provider wiring
        )

        use_json = args.json or not sys.stdout.isatty()
        print(to_json(report) if use_json else to_text(report))
        return 0

    return 1


if __name__ == "__main__":
    raise SystemExit(main())
```

- [ ] **Step 5: Write examples/sample_evidence.json**

```json
{
  "avs_match": "AVS check returned Y/Y (full match) at time of sale.",
  "cvv_match": "",
  "customer_history": "Customer has 3 prior completed orders over the past 6 months, same shipping address."
}
```

- [ ] **Step 6: Run test to verify it passes**

Run: `cd packages/disputeguard && python -m pytest tests/test_cli.py -v`
Expected: 2 passed

- [ ] **Step 7: Commit**

```bash
git add packages/disputeguard/disputeguard/render.py packages/disputeguard/disputeguard/cli.py packages/disputeguard/examples/sample_evidence.json packages/disputeguard/tests/test_cli.py
git commit -m "feat(disputeguard): add report rendering and CLI"
```

---

### Task 9: Examples — framework integration snippets

**Files:**
- Create: `packages/disputeguard/examples/README.md`
- Create: `packages/disputeguard/examples/fastapi_webhook.py`
- Create: `packages/disputeguard/examples/django_view.py`

These are documentation/demo files, not covered by the automated test suite,
but each is written to be directly runnable/copy-pasteable — this is one of
the adoption-focused requirements from the spec.

- [ ] **Step 1: Write examples/README.md**

```markdown
# disputeguard examples

- `sample_evidence.json` — a sample evidence bundle for reason code `10.4`
  with one missing field, for trying the CLI immediately:

  ```bash
  disputeguard check sample_evidence.json --reason-code 10.4 --deadline 2099-01-01
  ```

- `fastapi_webhook.py` — a FastAPI endpoint that checks evidence quality as
  part of a dispute-intake webhook, before the merchant submits to Visa.
- `django_view.py` — the same pattern as a Django view.
```

- [ ] **Step 2: Write examples/fastapi_webhook.py**

```python
"""Example: check dispute evidence inside a FastAPI webhook handler.

Run: pip install disputeguard fastapi uvicorn
     uvicorn examples.fastapi_webhook:app --reload
"""
from fastapi import FastAPI
from pydantic import BaseModel

from disputeguard import check_evidence

app = FastAPI()


class DisputeIntake(BaseModel):
    reason_code: str
    deadline: str
    evidence: dict[str, str]


@app.post("/disputes/precheck")
def precheck_dispute(payload: DisputeIntake):
    """Called when a dispute-evidence bundle is assembled, before submission."""
    report = check_evidence(
        reason_code=payload.reason_code,
        deadline=payload.deadline,
        evidence=payload.evidence,
        provider=None,  # swap in OpenAIProvider()/AnthropicProvider() for content judgment
    )
    return {
        "verdict": report.verdict,
        "score": report.score,
        "action_items": report.action_items,
    }
```

- [ ] **Step 3: Write examples/django_view.py**

```python
"""Example: check dispute evidence inside a Django view.

Wire this into urls.py as a normal function-based view.
"""
import json

from django.http import JsonResponse
from django.views.decorators.csrf import csrf_exempt

from disputeguard import check_evidence


@csrf_exempt
def precheck_dispute(request):
    payload = json.loads(request.body)
    report = check_evidence(
        reason_code=payload["reason_code"],
        deadline=payload["deadline"],
        evidence=payload["evidence"],
        provider=None,  # swap in OpenAIProvider()/AnthropicProvider() for content judgment
    )
    return JsonResponse(
        {"verdict": report.verdict, "score": report.score, "action_items": report.action_items}
    )
```

- [ ] **Step 4: Commit**

```bash
git add packages/disputeguard/examples/README.md packages/disputeguard/examples/fastapi_webhook.py packages/disputeguard/examples/django_view.py
git commit -m "docs(disputeguard): add FastAPI and Django integration examples"
```

---

### Task 10: README, DETAILS.md, docs/USAGE.md

**Files:**
- Create: `packages/disputeguard/README.md`
- Create: `packages/disputeguard/DETAILS.md`
- Create: `packages/disputeguard/docs/USAGE.md`

- [ ] **Step 1: Write README.md**

```markdown
# disputeguard

[![CI](https://github.com/jay-tank/disputeguard/actions/workflows/ci.yml/badge.svg)](https://github.com/jay-tank/disputeguard/actions/workflows/ci.yml)
[![PyPI](https://img.shields.io/pypi/v/disputeguard.svg)](https://pypi.org/project/disputeguard/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Checks whether a chargeback dispute-evidence bundle actually satisfies
Visa's reason-code-specific evidence requirements — **before** you submit
it. Representment windows are days, not weeks, and a weak submission
auto-loses; this catches the gaps while there's still time to fix them.

No open-source tool does this today — the space is dominated by paid
platforms (Stripe Smart Disputes, Chargeflow, Lorikeet).

## Quick start — no API key needed

```bash
pip install disputeguard
disputeguard check examples/sample_evidence.json --reason-code 10.4 --deadline 2099-01-01
```

That runs in **rules-only mode**: it checks that every required piece of
evidence is present and the deadline hasn't passed — no LLM, no signup,
instant result.

## With AI-judged evidence quality

Rules-only mode can tell you a field is empty. It can't tell you whether
the *content* of a customer email actually proves delivery. For that, add
a provider:

```python
from disputeguard import check_evidence
from disputeguard.providers.anthropic_provider import AnthropicProvider

report = check_evidence(
    reason_code="10.4",
    deadline="2026-08-25",
    evidence={
        "avs_match": "AVS check returned Y/Y full match.",
        "cvv_match": "CVV verified at time of sale.",
        "customer_history": "3 prior completed orders, same address.",
    },
    provider=AnthropicProvider(),  # or OpenAIProvider(), or OllamaProvider() for a free local model
)

print(report.verdict)        # "ready" | "weak" | "missing-required"
print(report.score)          # 0-100
print(report.action_items)   # ["Strengthen evidence for '...' — ...", ...]
```

No paid API? Use `OllamaProvider()` with a local model — same interface,
zero cost.

## Async

```python
from disputeguard import acheck_evidence
report = await acheck_evidence(reason_code="10.4", deadline="2026-08-25", evidence={...})
```

## v0.1 scope

- Visa only, 6 reason codes: `10.4`, `13.1`, `13.3`, `13.6`, `12.6.1`, `13.7`.
- Not in scope yet: Mastercard/Amex/Discover, auto-drafting the rebuttal
  letter, direct submission to Visa.

See [DETAILS.md](DETAILS.md) for the full design, and
[docs/USAGE.md](docs/USAGE.md) for the complete API/CLI reference.

## Integration examples

See [examples/](examples/) for FastAPI and Django webhook handlers.
```

- [ ] **Step 2: Write DETAILS.md**

```markdown
# disputeguard — Design Details

## Why this exists

Chargeback dispute-evidence quality checking is currently a paid-SaaS-only
space (Stripe Smart Disputes, Chargeflow, Lorikeet, Fini) — verified via
research at design time, no open-source tool does this. Judging whether
evidence *content* is sufficient (not just present) genuinely requires
language understanding, which is why this isn't just a form validator.

## Architecture — three layers, in order

1. **Deterministic gate** (`gate.py`) — no LLM, no network call. Checks the
   reason code is supported, the representment deadline hasn't passed, and
   each required evidence slot has content. Empty slots are reported
   `missing` immediately and never reach the LLM layer.
2. **Criteria checklists** (`criteria.py`) — paraphrased, original summaries
   of what each Visa reason code's evidence should demonstrate, built from
   publicly available dispute-guide descriptions. Not verbatim Visa
   rulebook text.
3. **LLM judgment layer** (`judge.py` + `providers/`) — for every criterion
   that passed the gate, a pluggable `Provider` judges content sufficiency:
   `met`, `partial`, or `missing`, with a one-sentence reasoning. Built-in
   providers: OpenAI, Anthropic, Ollama (free/local), and `FakeProvider`
   (scripted, used throughout the test suite).

## Scoring and verdict

- Score: average of each criterion's status (`met`=1.0, `partial`=0.5,
  `missing`=0.0) as a percentage.
- Verdict: `missing-required` if the deadline has passed or any criterion is
  `missing`; `weak` if any criterion is `partial`; `ready` otherwise.

## Testing

- `gate.py`/`criteria.py`: pure-function unit tests, no mocking.
- `judge.py`/`core.py`: tested exclusively against `FakeProvider` — fully
  deterministic, no network calls, safe for CI.
- Real provider adapters: covered by `tests/integration/`, skipped unless
  the relevant API key (or a local Ollama instance) is present. Run manually
  before a release, not part of the default CI gate.

## Explicitly out of scope for v0.1

- Mastercard, Amex, Discover.
- Auto-drafting the dispute rebuttal letter itself.
- Any direct network/API integration for auto-submission to Visa.
```

- [ ] **Step 3: Write docs/USAGE.md**

```markdown
# disputeguard — Usage Reference

## Installation

```bash
pip install disputeguard              # rules-only mode works with no extras
pip install disputeguard[openai]      # + OpenAIProvider
pip install disputeguard[anthropic]   # + AnthropicProvider
# OllamaProvider needs no extra — it's a plain HTTP call via httpx (a core dependency)
```

## Library API

### `check_evidence(*, reason_code, deadline, evidence, provider=None) -> DisputeReport`

- `reason_code`: one of `"10.4"`, `"13.1"`, `"13.3"`, `"13.6"`, `"12.6.1"`, `"13.7"`.
- `deadline`: `"YYYY-MM-DD"` representment deadline.
- `evidence`: `dict[str, str]` mapping evidence-slot names to their text
  content (see `criteria.py`'s `required_slot` field for the slot names each
  reason code expects).
- `provider`: `None` for rules-only mode, or an instance of `OpenAIProvider`,
  `AnthropicProvider`, `OllamaProvider`, or your own `Provider` implementation.

Returns a `DisputeReport`:

```python
@dataclass(frozen=True)
class DisputeReport:
    verdict: str          # "ready" | "weak" | "missing-required"
    score: int             # 0-100
    criteria: list[CriterionResult]
    action_items: list[str]
```

### `acheck_evidence(...)` — same signature, `await`-able, uses each
provider's `ajudge()`.

## CLI

```bash
disputeguard check <evidence.json> --reason-code <code> --deadline <YYYY-MM-DD> [--json]
```

- Prints human-readable output when run in a terminal, JSON automatically
  when the output is piped (or with `--json` explicitly).
- The CLI currently runs in rules-only mode only; wire a provider into your
  own script via the library API for LLM-judged results.

## Writing your own Provider

```python
from disputeguard.models import Criterion, JudgeResult

class MyProvider:
    def judge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        ...

    async def ajudge(self, criterion: Criterion, evidence_text: str) -> JudgeResult:
        ...
```

Anything implementing both methods satisfies the `Provider` protocol.
```

- [ ] **Step 4: Commit**

```bash
git add packages/disputeguard/README.md packages/disputeguard/DETAILS.md packages/disputeguard/docs/USAGE.md
git commit -m "docs(disputeguard): add README, DETAILS, and usage reference"
```

---

### Task 11: CI workflow

**Files:**
- Create: `packages/disputeguard/.github/workflows/ci.yml`

- [ ] **Step 1: Write .github/workflows/ci.yml**

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        python-version: ["3.10", "3.11", "3.12"]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-python@v5
        with:
          python-version: ${{ matrix.python-version }}
      - name: Install package with dev extras
        run: pip install -e ".[dev]"
      - name: Run tests (unit only, integration tests skip without API keys)
        run: pytest tests/ -v
```

- [ ] **Step 2: Verify locally that the same install+test flow works**

Run: `cd packages/disputeguard && pip install -e ".[dev]" && pytest tests/ -v`
Expected: all unit tests pass, integration tests skip

- [ ] **Step 3: Commit**

```bash
git add packages/disputeguard/.github/workflows/ci.yml
git commit -m "ci(disputeguard): add GitHub Actions test workflow"
```

---

### Task 12: Final full-suite verification

**Files:** none (verification only)

- [ ] **Step 1: Run the complete test suite from a clean install**

Run:
```bash
cd packages/disputeguard
python -m venv .venv-check && source .venv-check/bin/activate
pip install -e ".[dev]"
pytest tests/ -v
```
Expected: every unit test passes, all integration tests skip cleanly, exit code 0.

- [ ] **Step 2: Verify the CLI works end-to-end via the sample evidence file**

Run: `disputeguard check examples/sample_evidence.json --reason-code 10.4 --deadline 2099-01-01`
Expected: human-readable report showing `Verdict: MISSING-REQUIRED` (CVV match slot is empty in the sample file) and the corresponding action item.

- [ ] **Step 3: Clean up the throwaway venv**

Run: `deactivate && rm -rf .venv-check`

- [ ] **Step 4: Final commit**

```bash
git add -A
git commit -m "chore(disputeguard): v0.1 complete — ready for PyPI publish review" --allow-empty
```

(This step is a checkpoint, not a publish — actual `twine upload`/`gh release create` commands are a separate step requiring Jay's explicit per-command confirmation, per standing project rules.)

---

## Self-Review Notes

- **Spec coverage:** All spec sections have a corresponding task — deterministic gate (Task 3), criteria checklists (Task 2), pluggable LLM layer + 3 built-in providers + FakeProvider (Tasks 4-5), orchestration (Task 6), scoring/verdict (Task 7), sync+async API (Task 7), CLI with piped/terminal auto-detection (Task 8), rules-only zero-API-key mode (Tasks 6-8), framework examples (Task 9), packaging/README/DETAILS/USAGE/CI (Tasks 10-11).
- **Placeholder scan:** No TBDs; every code step contains complete, runnable code.
- **Type consistency:** `Criterion`, `CriterionResult`, `CriterionStatus`, `ResultSource`, `JudgeResult`, `DisputeReport`, `GateResult`, `Provider` are defined once (Tasks 1/3/4) and used identically by name across all later tasks.
- **Scope:** Single package, single cohesive spec — no decomposition needed.
