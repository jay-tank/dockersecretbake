# Packages Workspace — Progress Log

| Package | Ecosystem | Status | Notes |
|---|---|---|---|
| tenantlatch | Python / PyPI | Design in progress (brainstorming) | Automatic SQLAlchemy tenant-scoping middleware. Name verified available on PyPI. Core design decisions locked — see `claude-conversation.md` for details. Spec doc pending at `docs/superpowers/specs/`. |

## Abandoned/rejected candidates (for reference, don't re-litigate)

- **Agent cost-guardrail middleware** — crowded (tokenbudget, llm-cost-cap, agentbudget.dev already exist).
- **Dynamic MCP tool-loader** — crowded and research-solved (Portkey mcp-tool-filter, arXiv papers at 95-99.6% token reduction).
- **Prompt-injection runtime firewall** — crowded (pytector, promptsage, PISanitizer, LangChain native middleware in progress).
- **Repackaging the existing utility-list.md catalog as installable packages** — rejected by Jay: those already live as clonable GitHub repos; packaging them would let people skip the profile entirely.
