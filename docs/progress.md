# Packages Workspace — Progress Log

| Package | Ecosystem | Status | Notes |
|---|---|---|---|
| disputeguard | Python / PyPI | **Published** — v0.1.0 live on PyPI + GitHub | AI-powered chargeback/dispute-evidence quality checker (Visa, top 5-6 reason codes). Verified genuine OSS gap (commercial-SaaS-only space today: Stripe Smart Disputes, Chargeflow, Lorikeet, Fini). Local path: `python/disputeguard/`. GitHub: [github.com/jay-tank/disputeguard](https://github.com/jay-tank/disputeguard) (tagged `v0.1.0`, website field points at PyPI). PyPI: [pypi.org/project/disputeguard](https://pypi.org/project/disputeguard/) — verified `pip install disputeguard` works from a clean venv. Full design at `docs/superpowers/specs/2026-08-19-disputeguard-design.md`, implementation plan at `docs/superpowers/plans/2026-08-19-disputeguard-implementation.md`, push/publish process at `docs/package-push-and-publish.md`. |
| billing-invariant | Node.js / npm | **Published** — v0.1.0 live on npm + GitHub | Asserts Stripe subscription billing invariants (credit conservation, proration pairing, invoice-total consistency) against real event JSON. GitHub: [github.com/jay-tank/billing-invariant](https://github.com/jay-tank/billing-invariant). npm: [npmjs.com/package/billing-invariant](https://www.npmjs.com/package/billing-invariant) (Jay's npm account: `jaytank_dev`, no org — org is unnecessary for public packages, only needed for `@scope/` naming or teams) — verified `npm install billing-invariant` + `require()` works from a clean install. First publish caught a real gotcha: the extracted standalone repo gitignores `dist/`, so `npm publish` must run `npm install && npm run build` first or the published tarball silently ships without compiled output (caught before/via a bad first publish attempt — see `docs/package-push-and-publish.md` npm section for the corrected procedure). |
| netpolgap | Go / Go modules | **Published** — v0.1.0 live on GitHub + pkg.go.dev | Finds Kubernetes NetworkPolicy coverage gaps (namespaces with no policy, uncovered Services, dead policies). Caught and fixed a real bug pre-push: empty `podSelector` was incorrectly treated as matching nothing instead of matching all pods. GitHub: [github.com/jay-tank/netpolgap](https://github.com/jay-tank/netpolgap) (tagged `v0.1.0`, homepage set to pkg.go.dev). pkg.go.dev: [pkg.go.dev/github.com/jay-tank/netpolgap](https://pkg.go.dev/github.com/jay-tank/netpolgap) — Go modules need no registry upload, just a git tag + one `go list -m ...@version` call against the public proxy to trigger indexing. |
| idorguard | PHP / Packagist | Pushed to GitHub — v0.1.0 tagged | AST-based (nikic/php-parser) static scanner for IDOR-prone route/request params used directly in a data lookup with no ownership check. GitHub: [github.com/jay-tank/idorguard](https://github.com/jay-tank/idorguard). Packagist publish in progress (submit via packagist.org, GitHub-login signup, then the auto-update webhook). |
| tenantlatch | Python / PyPI | Design paused (mid-brainstorming) | Automatic SQLAlchemy tenant-scoping middleware. Name verified available on PyPI. Core design decisions locked — see `claude-conversation.md` for details. Paused in favor of disputeguard per Jay's request to prioritize a genuinely AI-needed gap; resume later. Will live under `python/` once resumed. |

**Naming note (2026-08-22):** every commit in this workspace and every
extracted standalone repo was found to be authored as `Jay
<akshit@tryspeed.com>` — an email verified on a *different* GitHub account
(`akshit-speed`), which caused GitHub to display the wrong author on pushed
repos even though push authentication was always correctly `jay-tank`. Local
git config for this repo is now `user.name=jay-tank` /
`user.email=97581014+jay-tank@users.noreply.github.com`, and every commit in
the main monorepo and all `repos/*-repo` standalone histories was rewritten
(via `git-filter-repo` + a mailmap) to show `jay-tank` as author. The 4
already-pushed repos (disputeguard, billing-invariant, netpolgap, idorguard)
still need a force-push of the rewritten history to fix their live GitHub
pages — pending Jay's explicit go-ahead per the force-push safety rule. See
[[github-account-restriction]] in memory.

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
