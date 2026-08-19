# Packages Workspace — Progress Log

| Package | Ecosystem | Status | Notes |
|---|---|---|---|
| disputeguard | Python / PyPI | Spec approved, ready for implementation plan | AI-powered chargeback/dispute-evidence quality checker (Visa, top 5-6 reason codes). Verified genuine OSS gap (commercial-SaaS-only space today: Stripe Smart Disputes, Chargeflow, Lorikeet, Fini). Full design at `docs/superpowers/specs/2026-08-19-disputeguard-design.md`. |
| tenantlatch | Python / PyPI | Design paused (mid-brainstorming) | Automatic SQLAlchemy tenant-scoping middleware. Name verified available on PyPI. Core design decisions locked — see `claude-conversation.md` for details. Paused in favor of disputeguard per Jay's request to prioritize a genuinely AI-needed gap; resume later. |

## Abandoned/rejected candidates (for reference, don't re-litigate)

- **Agent cost-guardrail middleware** — crowded (tokenbudget, llm-cost-cap, agentbudget.dev already exist).
- **Dynamic MCP tool-loader** — crowded and research-solved (Portkey mcp-tool-filter, arXiv papers at 95-99.6% token reduction).
- **Prompt-injection runtime firewall** — crowded (pytector, promptsage, PISanitizer, LangChain native middleware in progress).
- **Repackaging the existing utility-list.md catalog as installable packages** — rejected by Jay: those already live as clonable GitHub repos; packaging them would let people skip the profile entirely.
