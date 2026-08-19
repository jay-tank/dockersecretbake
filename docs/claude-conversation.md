# Claude Code Conversation Backup — Packages Workspace

> Running history of decisions made in Claude Code sessions for this
> workspace. Newest entries appended at the bottom. Internal planning file —
> not part of any published package.

---

## 2026-08-19 — Session 1: Inventory, pivot, and tenantlatch design

**Step 1 — Inventory & triage (existing utility catalog)**
- Read `utility/general/utility-list.md` and `memory.md`, and the
  `utility/github/` + `utility/hashnode/` folder listings (~148 utilities).
- Produced a full triage table (maturity, technical depth, originality,
  interview-signal scores) and an initial 12-item shortlist for publishing
  existing utilities as packages (toolens, askance, mcpwary, trustload,
  ragmoat, skewscout, chunksync, reqwhittle, weftline, fieldsentry,
  statepeek, gqlvet, sigmasmith).
- Drafted a Step 2 publishing plan (PyPI for the Python AI/MLOps cluster, Go
  + GitHub Releases for the systems-tool cluster).

**Pivot (user decision):** Don't package the existing utilities — they
already live on GitHub as clonable repos; wrapping them as installable
packages would let people skip visiting the GitHub profile entirely. Instead:
find genuinely new, unclaimed package opportunities in AI/fintech/MLOps/
security that people would install as a real ongoing dependency.

**Step 1 (revised) — Cheap research pass**
Ran 4 targeted web searches (not a deep-research fan-out, per standing
token-budget rule) on 2026 developer pain points:
- Agentic AI: cost volatility (#1 stated pain point) and prompt-injection
  risk (#2) now outrank model reliability.
- MCP: tool definitions cost 10–32x more tokens than CLI equivalents; teams
  with 50+ tools see agents struggle at tool selection.
- Fintech: flat multi-tenant data isolation (tenant ID as a param instead of
  enforced at the query layer) called out as an unsolved architecture gap.
- npm supply-chain worms stealing CI secrets via postinstall scripts are an
  active 2026 threat class.

Candidate ideas generated: (1) agent cost-guardrail middleware, (2) dynamic
MCP tool-loader, (3) prompt-injection runtime firewall, (4) tenant-scoping
ORM middleware, (5) install-time supply-chain sandbox gate.

**Competitor verification pass**
- Cost-guardrail middleware: crowded (`tokenbudget`, `llm-cost-cap`,
  `agentbudget.dev`, Tokonomics already exist).
- Dynamic MCP tool-loader: crowded and research-solved (Portkey's
  `mcp-tool-filter`, `mcp-ts`, two arXiv papers already claiming 95–99.6%
  token reduction).
- Prompt-injection runtime firewall: crowded (`pytector`, `promptsage`,
  `PISanitizer`, LangChain building native middleware).
- Tenant-scoping ORM middleware: Prisma (productized via ZenStack) and
  Drizzle (`drizzle-multitenant`) already have this — but **no dedicated
  SQLAlchemy package was found**. Genuine, verified, unclaimed gap.

**Decision:** Pursue the SQLAlchemy tenant-scoping gap.

**Step 1 (design) — Brainstorming `tenantlatch`**
Using `superpowers:brainstorming`, decisions locked in so far:
- Scope: ORM-only for v0.1 (not raw Core).
- Tenant context propagation: `contextvars.ContextVar` (correct under both
  sync and async, unlike thread-locals).
- Enforcement mechanism: SQLAlchemy's `do_orm_execute` event listener
  (SQLAlchemy's own documented extension point for row-level-security-style
  patterns) — zero call-site changes required.
- Model opt-in: a `TenantMixin` base class (explicit, discoverable,
  co-located with the model definition, matches existing mixin conventions
  like `TimestampMixin`).
- Fail-safe behavior: raise `MissingTenantContextError` (fail loud) if a
  tenant-scoped model is queried with no tenant set in context; an explicit
  `bypass_tenant_scope()` context manager is the sanctioned escape hatch for
  admin/migration code.
- Package name: **`tenantlatch`** — verified available on PyPI (checked
  alongside 9 other candidates, all free); chosen over `orgmoat` specifically
  to avoid naming collision with the existing `ragmoat` utility's "-moat"
  isolation-concept suffix.
- Relationship loading (e.g. `Order.line_items`) will be covered via
  SQLAlchemy's `with_loader_criteria`, so lazy/eager-loaded relationships on
  tenant-scoped models can't bypass the query-level filter — closes the
  loophole that would otherwise undermine the whole guarantee.

**Still open / next design questions:** testing strategy, exact v0.1 feature
boundary/cutline, remaining smaller API details — then write the full spec
to `docs/superpowers/specs/` per the brainstorming skill's process, get
sign-off, and move to an implementation plan.

**Housekeeping:** Created `docs/` as the single home for all workspace
Markdown files going forward (this file included). No pre-existing `.md`
files existed in this workspace prior to this — it started empty.

---

## 2026-08-19 — Session 1 (cont'd): Pivot to a genuinely AI-needed gap — disputeguard

**Pivot (user decision):** Rather than the tenantlatch structural gap
(non-AI), find an area where AI is *genuinely* needed (not just
AI-adjacent tooling) with a clear, current gap. Paused tenantlatch's design
mid-brainstorming to pursue this.

**Research pass 1 (broad):** Searched dependency-upgrade-risk assessment,
flaky-test root-cause classification, stale-docstring/comment drift
detection, PR-description-diff semantic review, and mock/API drift
detection. **All five were found to be crowded** — this is the most active
area of tooling investment right now, so obvious "LLM as judge" ideas are
already claimed, several by funded startups (Snyk, GitHub Dependabot AI
agents, CopilotKit's `aimock`, PactFlow's Drift, DocChecker, pytector,
promptsage, PR-Agent, PR-AF, etc.).

**Research pass 2 (narrowed to fintech):** Per Jay's direction, narrowed to
fintech-domain problems needing LLM judgment specifically:
- Chargeback/dispute-evidence quality checking — **verified genuine OSS
  gap**: dominated entirely by paid commercial SaaS (Stripe Smart Disputes,
  Chargeflow, Lorikeet, Fini); no open-source tool does this.
- Bank-transaction-memo categorization — crowded (many AI categorization
  tools already exist).
- Secret-scanner false-positive/live-credential judging — already solved
  deterministically by TruffleHog/Gitleaks (no LLM needed, not a gap).

**Decision:** Pursue disputeguard (chargeback dispute-evidence quality
checker). Name verified free on PyPI (checked alongside 9 other candidates).

**Design (brainstorming → approved spec):**
Full design at `docs/superpowers/specs/2026-08-19-disputeguard-design.md`.
Key decisions:
- Scope: Visa only, top 5-6 reason codes by dispute volume for v0.1.
- Evidence-requirement criteria: original paraphrased checklists built from
  public dispute-guide summaries — not verbatim Visa rulebook text
  (proprietary/licensed) — to stay on solid legal ground while still
  providing real domain value.
- Three-layer architecture: (1) deterministic structural-completeness gate
  (no LLM — checks required evidence slots aren't empty, deadline still
  open), (2) criteria checklist data module, (3) LLM judgment layer for
  content *sufficiency* only on criteria that passed the structural gate —
  LLM calls are never wasted on trivially-checkable absence.
- Pluggable `Provider` protocol; built-in OpenAI, Anthropic, and Ollama
  (local/free) adapters; `FakeProvider` for deterministic CI testing.
- Sync + async API (`check_evidence` / `acheck_evidence`).
- Library + thin CLI, auto-detects piped (JSON) vs terminal (human-readable)
  output.
- **Adoption-focused additions** (explicitly requested by Jay: "do the best
  so users can use our packages widely"): a zero-API-key `rules-only` mode
  so a first-time visitor gets real value with no signup; Ollama support to
  remove the "costs money to try" objection; async API for the FastAPI/async
  webhook audience; framework integration snippets in docs, not just API
  reference; GitHub topics + CI/PyPI/license badges for discoverability.
- Explicitly out of v0.1 scope: Mastercard/Amex/Discover, auto-drafting the
  rebuttal letter itself, direct network API submission integration.

Spec self-reviewed (no placeholders/contradictions found) and committed.
Initialized a local git repo for this workspace at this point (nothing
pushed anywhere) specifically to track the docs/spec history going forward.

**Next step:** Jay to review the written spec; once approved, move to
`writing-plans` for the implementation plan.
