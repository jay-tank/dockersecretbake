# Design details

## The gap

Docker's own documentation, and countless blog posts and Stack Overflow
answers, describe this exact footgun: `depends_on`'s default condition
(`service_started`, implicit in the short-form list syntax) only waits for a
dependency's container process to start, not for the service inside it to be
ready. The long-form `condition: service_healthy` exists specifically to fix
this, gated on the dependency having a `healthcheck` defined. The gap this
tool targets isn't "people don't know this exists" — it's extremely
well-documented — it's that nothing *checks* it: a service's `healthcheck`
and every one of its dependents' `depends_on` conditions live in different
parts of the file (or different services entirely), so nothing catches the
drift when one gets added or changed without updating the other.

### What already exists, and what it doesn't cover

- **hadolint** lints `Dockerfile` syntax and instruction-level best practices
  (e.g. pin versions, avoid `apt-get upgrade`). It has no concept of a
  Compose file's `services:` graph at all — out of scope by design.
- **DCLint** (`docker-compose-linter`, zavoloklom) and **compose-lint**
  (tmatens) are real, actively maintained Compose-file linters. compose-lint
  is explicitly security-focused (OWASP/CIS Docker Benchmark: privileged
  containers, unpinned images, hard-coded credentials, host networking) and
  has a rule for `healthcheck: { disable: true }` being present at all
  (flagging that a healthcheck was deliberately turned off) — but neither
  tool cross-references one service's `healthcheck` presence against
  *another* service's `depends_on` condition. That specific cross-reference
  — the one this footgun actually requires catching — was not found in any
  dedicated compose-linting tool as of this writing (verified via web search
  in August 2026; DCLint and compose-lint were the two actively-maintained
  general-purpose Compose linters found, alongside broader "awesome-docker"
  style lists that don't name a tool doing this specific check).

composehealthgap is deliberately narrow: it does one cross-reference check
that general-purpose Compose linters don't do, rather than trying to
duplicate their broader rule sets.

## Why CH001 is a blocker and CH002 is only a warning

- **CH001** has no ambiguity: a `healthcheck` block exists, which is
  deliberate authoring effort, and yet nothing in the file waits on it
  becoming healthy. There's no legitimate reason to define a healthcheck a
  dependent doesn't use — either the healthcheck was added and the dependent
  wasn't updated (the common case this tool exists for), or the dependent
  genuinely doesn't need to wait (rare, and better expressed by removing the
  healthcheck or documenting why, not by silently ignoring it).
- **CH002** is inherently lower-confidence: not every dependency needs a
  healthcheck at all. A lightweight sidecar, a log shipper, or a one-shot
  init container may start near-instantly and never need one. composehealthgap
  can't tell "this dependency needs a healthcheck and doesn't have one" from
  "this dependency doesn't need one" by structure alone — so it narrows CH002
  to dependencies whose *image name* matches a short list of common backing
  services (`postgres`, `mysql`, `mariadb`, `redis`, `mongo`, `rabbitmq`,
  `elasticsearch`, `kafka`) where a missing healthcheck is disproportionately
  likely to be an oversight rather than a deliberate choice, and reports it as
  a warning rather than a blocker. `--strict` exists for teams that want it
  enforced anyway.

## The backing-service image-name heuristic's honest limits

CH002's image match is `strings.Contains` on the lowercased `image:` value
against eight fixed substrings. This is genuinely just string matching, not
image introspection:

- It matches on the image reference as written, so a custom-tagged internal
  mirror image like `internal-registry.example.com/db/postgres-custom:16`
  still matches (via `postgres`) — a private repo path segment like
  `my-mongo-wrapper` also matches (via `mongo`) even if the actual image is
  something else entirely built on top of it.
- It will not match a backing service given a name that doesn't contain any
  of the eight substrings (e.g. `image: mycompany/pg:16`, a custom-named
  Postgres wrapper, or any backing-service technology not on the list at all
  — Cassandra, ScyllaDB, etcd, etc. are not covered in v0.1).
- It says nothing about whether the healthcheck, if added, would actually be
  correct — only that depends_on/healthcheck-plumbing is worth a second look.

This is a precision/recall tradeoff made explicitly in favor of a short,
auditable, false-positive-resistant list over a broader but noisier one.
Extending the list, or replacing it with something smarter (e.g. matching
well-known exposed ports), is a reasonable future enhancement but out of
scope for v0.1.

## The `healthcheck: { disable: true }` edge case

Compose lets a service explicitly disable an inherited healthcheck (e.g. one
baked into a base image) via:

```yaml
healthcheck:
  disable: true
```

composehealthgap treats this as **not** having an active healthcheck — the
`healthcheck` YAML key is present, but Compose itself will not run any health
check for that service, so `condition: service_healthy` on a dependent would
never resolve. Counting a disabled healthcheck as "has a healthcheck" would
make CH001 fire on entries that could never be fixed by adding
`condition: service_healthy` (it would hang forever), and would suppress the
CH002 warning that's actually appropriate here. See
`testdata/disabled-healthcheck.yaml` for the exact case this decision covers.
An empty-but-present block (`healthcheck: {}`) is the opposite case — Compose
treats an empty healthcheck block as inherited/default rather than disabled,
so composehealthgap counts it as active.

## Data model and parsing scope

`parse.go` decodes a single Compose YAML document's top-level `services:`
map. For each service it records:

- `image` (string, may be empty for a `build:`-only service — CH002's image
  heuristic simply never matches an empty string).
- Whether an active (non-`disable: true`) `healthcheck` block is present.
- Its normalized `depends_on` list, decoded from either YAML shape Compose
  accepts:
  - **Short-form**: `depends_on: [a, b]` — a plain YAML sequence of service
    names, normalized to `condition: service_started`.
  - **Long-form**: `depends_on: { a: { condition: service_healthy }, b: {} }`
    — a YAML mapping; a present entry with no explicit `condition` also
    normalizes to `service_started`, matching Compose's own default.

Both shapes are decoded via a custom `UnmarshalYAML` on an internal
`rawDependsOn` type that switches on the underlying YAML node kind
(`SequenceNode` vs `MappingNode`), since neither Go's type system nor
yaml.v3's default decoding can express "could be either shape" on a single
struct field.

## Deliberate non-goals for v0.1

- **No multi-file / `include:` / override resolution.** Compose supports
  splitting a project across multiple files (`docker-compose.override.yml`,
  `include:`). composehealthgap reads exactly one file (or resolves one
  standard filename from a directory) and does not merge overlays. A
  `depends_on` entry referencing a service not defined in the file it was
  given is silently skipped rather than guessed at (see
  `TestCheckCompose_UnknownDependencySkipped`).
- **No healthcheck *content* validation.** Whether a `healthcheck.test`
  command is actually correct (right port, right endpoint, sane
  interval/timeout/retries) is a separate, intent-dependent question —
  composehealthgap only checks presence and whether it's waited on.
- **No live Compose project / Docker daemon access.** Keeping
  composehealthgap file-in, findings-out keeps it usable in CI without a
  running Docker daemon, and keeps output reproducible across runs.
- **`build:`-only services** are supported (empty `image:` field) but will
  never trigger CH002, since the image-name heuristic has nothing to match
  against — a documented, not silently swallowed, limitation.
