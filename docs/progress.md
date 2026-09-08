# Packages Workspace — Progress Log

**This table is the single source of truth for package inventory, status,
and counts.** Other docs (`README.md`, `package-push-and-publish.md`) link
here rather than repeating exact numbers — if you're updating a count,
update it here first and don't duplicate it elsewhere.

Last verified: 2026-09-07 (live GitHub/registry spot-check of every pushed
package — see verification method below).

**Sourcing new package ideas:** see `trend-themes.md` for the current
theme list (Agentic AI, LLMOps, Platform Engineering, FinOps, Cloud/K8s
Security, etc.) to draw concepts from — every idea still goes through the
normal dedup/gap-check pipeline before being built.

## Summary

- **70** packages exist on disk across 7 languages.
- **12** are pushed to GitHub — all 12 of those are also fully published to
  their registry (no package is currently in a "pushed but not published"
  state).
- **58** are built locally only (not yet pushed anywhere).

| Language | On disk | Pushed+Published |
|---|---|---|
| Python | 15 | 2 |
| Go | 32 | 6 |
| Node.js | 14 | 1 |
| Ruby | 3 | 0 |
| Java | 2 | 1 |
| PHP | 2 | 1 |
| Rust | 2 | 1 |
| **Total** | **70** | **12** |

Status legend: **Published** = pushed to GitHub AND live on the registry
(verified reachable). **Built** = complete locally (code, tests, README,
DETAILS, LICENSE, CI workflow) but not yet pushed to GitHub.

## Published packages (12)

| Package | Ecosystem | Registry link | One-line description |
|---|---|---|---|
| disputeguard | Python / PyPI | [pypi.org/project/disputeguard](https://pypi.org/project/disputeguard/) | AI-powered chargeback/dispute-evidence quality checker (Visa top reason codes). |
| agentmemorytaintgap | Python / PyPI | [pypi.org/project/agentmemorytaintgap](https://pypi.org/project/agentmemorytaintgap/) | Catches untrusted content being written into an AI agent's long-term memory as if it were a trusted fact. |
| billing-invariant | Node.js / npm | [npmjs.com/package/billing-invariant](https://www.npmjs.com/package/billing-invariant) | Asserts Stripe subscription billing invariants (credit conservation, proration pairing, invoice-total consistency) against real event JSON. |
| netpolgap | Go / pkg.go.dev | [pkg.go.dev/github.com/jay-tank/netpolgap](https://pkg.go.dev/github.com/jay-tank/netpolgap) | Finds Kubernetes NetworkPolicy coverage gaps (namespaces with no policy, uncovered Services, dead policies). |
| checkpointleak | Go / pkg.go.dev | [pkg.go.dev/github.com/jay-tank/checkpointleak](https://pkg.go.dev/github.com/jay-tank/checkpointleak) | Flags ML model checkpoint/weight files committed or left in output dirs that shouldn't be. |
| composehealthgap | Go / pkg.go.dev | [pkg.go.dev/github.com/jay-tank/composehealthgap](https://pkg.go.dev/github.com/jay-tank/composehealthgap) | Finds the Docker Compose `depends_on` / `healthcheck` gap before it costs an outage. |
| cronoverlapgap | Go / pkg.go.dev | [pkg.go.dev/github.com/jay-tank/cronoverlapgap](https://pkg.go.dev/github.com/jay-tank/cronoverlapgap) | Flags Kubernetes CronJobs relying on default overlap/concurrency behavior that can double-run. |
| grpcauthgap | Go / pkg.go.dev | [pkg.go.dev/github.com/jay-tank/grpcauthgap](https://pkg.go.dev/github.com/jay-tank/grpcauthgap) | Static analyzer for Go gRPC servers that flags missing per-method auth checks. |
| shellhistleak | Go / pkg.go.dev | [pkg.go.dev/github.com/jay-tank/shellhistleak](https://pkg.go.dev/github.com/jay-tank/shellhistleak) | Dependency-free Go CLI that scans shell history files for leaked secrets/credentials. |
| idorguard | PHP / Packagist | [packagist.org/packages/jay-tank/idorguard](https://packagist.org/packages/jay-tank/idorguard) | AST-based (nikic/php-parser) static scanner for IDOR-prone route/request params used directly in a data lookup with no ownership check. |
| scopeward | Java / Maven Central | [repo1.maven.org/maven2/io/github/jay-tank/scopeward](https://repo1.maven.org/maven2/io/github/jay-tank/scopeward/) | JUnit 5 extension + DSL for testing `StructuredTaskScope` cancellation/shutdown semantics (Java 21+ structured concurrency). |
| serdedrift | Rust / crates.io | [crates.io/crates/serdedrift](https://crates.io/crates/serdedrift) | Diffs two versions of Rust source and flags serde struct/enum wire-format-breaking changes. |

All 12 verified live on 2026-09-07 via `curl` HTTP-status checks against
the GitHub repo page and the registry API endpoint for each (PyPI JSON API,
npm registry, Packagist package JSON, Maven Central `repo1.maven.org`, the
Go module proxy `proxy.golang.org/.../@v/list`, and crates.io API).

## Built-only packages (58) — not yet pushed

### Python (13)

| Package | Description |
|---|---|
| asyncleak | Flags fire-and-forget `asyncio.create_task()` calls with no error handling/reference kept. |
| attackgap | Coverage-gap and staleness analysis for Sigma detection rules against a threat framework. |
| docparity | Detects drift between a function's docstring parameters and its real signature. |
| embedpin | Catches silent embedding-model/version/dimension mismatches in vector stores. |
| embedstale | Vector-DB-agnostic staleness checker for RAG pipelines. |
| experimenttag | Flags MLflow/Weights & Biases experiment-tracking runs missing required tags/metadata. |
| finetuneleak | Scans LLM fine-tuning dataset files (JSONL/CSV) for PII/secret leakage. |
| fxguard | Catches currency decimal-place assumption bugs before they reach production. |
| helpdrift | Diffs a CLI tool's real `--help` output against its documented usage block. |
| llmfallbackgap | Detects LLM completion/chat calls (OpenAI, Anthropic, litellm, Cohere, etc.) with no fallback/retry path. |
| logtemplatedrift | Cross-references log statements in source against the log schema/template they claim to follow. |
| migrationfork | Zero-configuration static analyzer that detects diverging/forked DB migration histories. |
| readreplicalaggap | Flags a write to a primary DB connection immediately followed by a read from a replica with no lag guard. |

### Go (27)

| Package | Description |
|---|---|
| admissionwebhookfailgap | Flags Kubernetes `ValidatingWebhookConfiguration`/`MutatingWebhookConfiguration` with unsafe failure-policy defaults. |
| alertdurationgap | Finds Prometheus/Alertmanager alerting rules with no `for:` duration set. |
| changelogdrift | Flags a version bump in a package manifest with no corresponding changelog entry. |
| crdshift | Statically checks a Kubernetes CRD manifest's declared schema versions for breaking drift. |
| dbconnpoolgap | Finds database connection pool construction sites with no maximum-size limit set. |
| dbindexgap | Flags foreign-key columns in raw SQL migrations with no supporting index. |
| dockersecretbake | Flags Dockerfile `ENV`/`ARG` instructions that bake secrets into image layers. |
| dotenvleak | Dependency-free Go CLI that finds `.env` files leaked into version control or build artifacts. |
| envvartypogap | Finds environment variable names read in source that are a likely typo of a name defined elsewhere. |
| flagstale | Finds feature-flag checks in source code that are now dead code. |
| gitopsdrift | Resource-level drift detector between GitOps-declared desired state and the live cluster. |
| logsamplinggap | Flags log-sampling configuration with no explicit rate set. |
| pinsprawl | Detects Terraform/OpenTofu provider version-pin sprawl across a codebase. |
| ratelimitgap | Finds sensitive endpoints (login, password-reset, OTP-verify, signup, OTP-send) with no rate limit. |
| retrystorm | Flags HTTP/gRPC client retry configurations that can cause a retry storm (no backoff/jitter cap). |
| ridrift | Flags Reserved Instance / Savings Plan commitments quietly wasted by usage drift. |
| sqsvisibilitygap | Cross-references an AWS SQS queue's declared `VisibilityTimeout` against actual handler processing time. |
| terraformstatelockgap | Flags Terraform `backend` configuration blocks missing state locking. |
| testfocus | Turns a Go coverage profile + git commit history into a single ranked test-priority list. |
| tfplanstale | Flags a saved Terraform plan whose `.tf` source changed since the plan was generated. |
| sigverifygap | Flags CI/CD pipelines and K8s manifests that pull/deploy container images with no signature-verification step (`cosign verify`, Kyverno/Connaisseur policy) anywhere. |
| layerleakgap | Flags Dockerfile `ARG`→`RUN` dataflow that bakes a secret into a permanent image layer, even when the secret has no literal default value in source (complements `dockersecretbake`, which only covers `ENV`/`ARG` source-literal defaults). |
| otelspangap | Static gate flagging HTTP/gRPC/queue-consumer entrypoints (Go/Python/Node) with no OpenTelemetry span instrumentation anywhere in their body. |
| devcontainergap | Flags insecure `devcontainer.json` defaults — privileged mode, `docker.sock` mounts, dangerous capabilities, root-only user. |
| consumerdlqgap | Flags SQS/Pub-Sub/RabbitMQ/Kafka consumer config and code with no dead-letter-queue or bounded-retry path. |
| catalogownergap | Validates Backstage `catalog-info.yaml` for missing/placeholder owners, malformed entities, and services with no catalog entry at all. |

### Node.js (13)

| Package | Description |
|---|---|
| apispeccodedrift | Cross-references an OpenAPI 3.x spec against the actual route implementation for drift. |
| confmigrate | Diffs two versions of a flat config schema and flags unmigrated fields. |
| docfresh | Flags README/docs instructions referencing something no longer in the codebase. |
| dualguard | Detects Node.js dual-package hazard risk (require/import resolving to different module instances). |
| entitlementguard | Checks App Store / Google Play subscription-notification handlers for entitlement-state consistency. |
| graphqln1 | Flags GraphQL resolver functions performing an N+1 query pattern. |
| middlewareordergap | Flags Express routes registered before a required middleware (e.g. auth) is mounted. |
| mockdrift | Detects when a manual mock/test-double module has drifted from the real implementation's shape. |
| npminstallscriptgap | Offline CLI that scans installed `node_modules/` for packages running install scripts unexpectedly. |
| orphanexport | Flags a named export from a TS/JS package entry point that nothing internally references. |
| schemadrift | Detects structural drift between a hand-written TypeScript type and its runtime schema/validator. |
| seqfence | Validates a sequence of captured webhook events for out-of-order/replay issues. |
| untrustedcastgap | Flags TypeScript code that parses untrusted input and casts it without runtime validation. |

### Ruby (3)

| Package | Description |
|---|---|
| i18ndrift | Finds translation keys missing or blank across Rails I18n locale files. |
| queuewatchdog | Checks Rails 8 Solid Queue for jobs claimed by a dead worker (stale ownership). |
| rotorunbook | Lints an operational runbook (Markdown) for drift against actual on-call rotation config. |

### Java (1)

| Package | Description |
|---|---|
| logredact | Static analysis CLI that scans Java source for log statements passing unredacted sensitive fields. |

### PHP (1)

| Package | Description |
|---|---|
| sessionlock | Catches a PHP-specific concurrency footgun in PHP's default session handler under concurrent requests. |

### Rust (1)

| Package | Description |
|---|---|
| witdrift | Diffs two versions of a WIT (WebAssembly Interface Types) interface for breaking changes. |

Per-language built-only counts: Python 13, Go 20, Node 13, Ruby 3, Java 1,
PHP 1, Rust 1 = **52 built-only**, reconciling with the 64-total/12-published
summary above.

## Known drift found during the 2026-09-07 audit (fixed)

- **scopeward groupId mismatch:** the workspace dev copy at
  `java/scopeward/pom.xml` had `groupId io.github.jaytank` (no hyphen),
  but the actually-published, live-on-Maven-Central artifact (verified via
  `repo1.maven.org/maven2/io/github/jay-tank/scopeward/` returning real
  version metadata) uses `io.github.jay-tank` (hyphenated), matching the
  standalone extracted repo (`repos/scopeward-repo/pom.xml`) that was
  actually deployed. The workspace copy was out of sync with what got
  published. **Fixed:** `java/scopeward/pom.xml` groupId corrected to
  `io.github.jay-tank` so the workspace copy matches the live artifact.
  If you ever rebuild/redeploy scopeward, double check the groupId still
  reads `io.github.jay-tank` first.

## Design-paused candidates

| Package | Ecosystem | Status | Notes |
|---|---|---|---|
| tenantlatch | Python / PyPI | Design paused (mid-brainstorming) | Automatic SQLAlchemy tenant-scoping middleware. Name verified available on PyPI. Paused in favor of disputeguard. Not yet on disk under `python/`. |

## How to re-verify this table

```bash
# on-disk inventory
for lang in python go node ruby java php rust; do ls $lang; done | wc -l

# which are pushed (repo returns 200)
for n in $(ls repos | sed 's/-repo$//'); do
  code=$(curl -s -o /dev/null -w '%{http_code}' https://github.com/jay-tank/$n)
  echo "$n $code"
done

# registry liveness per ecosystem (examples)
curl -s -o /dev/null -w '%{http_code}\n' https://pypi.org/pypi/<name>/json
curl -s -o /dev/null -w '%{http_code}\n' https://registry.npmjs.org/<name>
curl -s -o /dev/null -w '%{http_code}\n' https://proxy.golang.org/github.com/jay-tank/<name>/@v/list
curl -s -o /dev/null -w '%{http_code}\n' https://packagist.org/packages/jay-tank/<name>.json
curl -s -A "Mozilla/5.0" -o /dev/null -w '%{http_code}\n' https://crates.io/api/v1/crates/<name>
curl -s -o /dev/null -w '%{http_code}\n' https://repo1.maven.org/maven2/io/github/jay-tank/<name>/
```

## Naming note (2026-08-22, historical)

Every commit in this workspace and every extracted standalone repo was once
authored as `Jay <akshit@tryspeed.com>` — an email verified on a *different*
GitHub account (`akshit-speed`), which caused GitHub to display the wrong
author on pushed repos even though push authentication was always correctly
`jay-tank`. Local git config for this repo was corrected to
`user.name=jay-tank` / `user.email=97581014+jay-tank@users.noreply.github.com`,
and history in the main workspace and all `repos/*-repo` standalone repos
was rewritten (via `git-filter-repo` + a mailmap) to show `jay-tank` as
author. This is resolved as of the last known state; if a fresh clone shows
a different author on old commits, re-check `git config user.name`/
`user.email` in this repo per `docs/ENVIRONMENT_SETUP.md`.

## Abandoned/rejected candidates (for reference, don't re-litigate)

- **Agent cost-guardrail middleware** — crowded (tokenbudget, llm-cost-cap, agentbudget.dev already exist).
- **Dynamic MCP tool-loader** — crowded and research-solved (Portkey mcp-tool-filter, arXiv papers at 95-99.6% token reduction).
- **Prompt-injection runtime firewall** — crowded (pytector, promptsage, PISanitizer, LangChain native middleware in progress).
- **Repackaging the existing utility-list.md catalog as installable packages** — rejected by Jay: those already live as clonable GitHub repos; packaging them would let people skip the profile entirely.
