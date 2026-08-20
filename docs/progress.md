# Packages Workspace — Progress Log

| Package | Ecosystem | Status | Notes |
|---|---|---|---|
| disputeguard | Python / PyPI | **Published** — v0.1.0 live on PyPI + GitHub | AI-powered chargeback/dispute-evidence quality checker (Visa, top 5-6 reason codes). Verified genuine OSS gap (commercial-SaaS-only space today: Stripe Smart Disputes, Chargeflow, Lorikeet, Fini). Local path: `python/disputeguard/`. GitHub: [github.com/jay-tank/disputeguard](https://github.com/jay-tank/disputeguard) (tagged `v0.1.0`, website field points at PyPI). PyPI: [pypi.org/project/disputeguard](https://pypi.org/project/disputeguard/) — verified `pip install disputeguard` works from a clean venv. Full design at `docs/superpowers/specs/2026-08-19-disputeguard-design.md`, implementation plan at `docs/superpowers/plans/2026-08-19-disputeguard-implementation.md`, push/publish process at `docs/package-push-and-publish.md`. |
| tenantlatch | Python / PyPI | Design paused (mid-brainstorming) | Automatic SQLAlchemy tenant-scoping middleware. Name verified available on PyPI. Core design decisions locked — see `claude-conversation.md` for details. Paused in favor of disputeguard per Jay's request to prioritize a genuinely AI-needed gap; resume later. Will live under `python/` once resumed. |

## Folder structure

Packages are organized by language/ecosystem under this workspace:

```
packages/
  python/
    disputeguard/     # this package's local build/dev copy
  # go/, node/, etc. — added as packages target those ecosystems
  docs/                # workspace-wide planning docs (this folder)
```

Note: the **published GitHub repo** for a package (e.g.
`github.com/jay-tank/disputeguard`) is a separate, standalone git history
extracted from this workspace (see `docs/package-push-and-publish.md`) —
its root is the package itself (matching the PyPI/npm/Go-module convention
that the repo root = the installable package), not nested under
`python/`. The `python/` organization is for this local workspace only.

## Abandoned/rejected candidates (for reference, don't re-litigate)

- **Agent cost-guardrail middleware** — crowded (tokenbudget, llm-cost-cap, agentbudget.dev already exist).
- **Dynamic MCP tool-loader** — crowded and research-solved (Portkey mcp-tool-filter, arXiv papers at 95-99.6% token reduction).
- **Prompt-injection runtime firewall** — crowded (pytector, promptsage, PISanitizer, LangChain native middleware in progress).
- **Repackaging the existing utility-list.md catalog as installable packages** — rejected by Jay: those already live as clonable GitHub repos; packaging them would let people skip the profile entirely.
