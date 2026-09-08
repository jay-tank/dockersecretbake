# Design details

## The gap (cheap research pass, September 2026)

Two web searches were run before building this: (1) "devcontainer.json
security linter privileged docker socket" and (2) "static analyzer
devcontainer.json misconfiguration".

Findings:

- The security risk itself is extremely well-documented — `--privileged`
  removing container isolation, and `/var/run/docker.sock` bind-mounts being
  equivalent to host root, are covered by the OWASP Docker Security Cheat
  Sheet, multiple dev-container-specific blog posts (e.g. "Where do you run
  your code? part II — devcontainer security", "Securing Devcontainers (part
  3) — Docker-in-Docker"), and Microsoft's own `vscode-dev-containers`
  Docker-in-Docker documentation.
- **VS Code itself does not yet ship this check.** A live, open upstream
  issue (microsoft/vscode#287765, "Add security settings to deny dangerous
  devcontainer configurations") proposes exactly this: blocking dangerous
  `runArgs` (`--privileged`, `--cap-add`, `--security-opt`, `--device`) and
  dangerous volume mounts. As of this writing it's a proposal, not a shipped
  feature — VS Code opens whatever `devcontainer.json` says without warning.
- The second search surfaced general Dev Container spec/tooling issues (JSON
  schema validation quirks, feature-loading bugs) but **no dedicated static
  analyzer or linter specifically for devcontainer.json's security-relevant
  fields** (`privileged`, `mounts`, `runArgs`, `remoteUser`). General
  container static-analysis tool lists (analysis-tools.dev's "Container"
  tag) list Dockerfile/image linters (hadolint, Trivy, Grype, Dockle) and
  Compose linters, not devcontainer.json linters.
- Conclusion: the security *problem* is well-known and well-articulated;
  the *tooling* to catch it in `devcontainer.json` before commit/merge is,
  as of this writing, an open proposal inside VS Code itself and otherwise
  absent as a standalone tool. devcontainergap fills that specific, narrow
  gap: a standalone, CI-runnable static check purpose-built for
  `devcontainer.json`'s own configuration, independent of whether the
  editor extension one day adds it.

## Why `privileged: true` is a blocker, not always a bug

`--privileged` is sometimes a deliberate, legitimate choice — most commonly
for Docker-in-Docker (DinD) development environments, where the dev
container itself needs to run a Docker daemon. devcontainergap still flags
it as a blocker by default because the failure mode of an *accidental*
privileged container (copy-pasted from an unrelated tutorial, or added to
silence an unrelated permission error and never revisited) is severe and the
check is cheap to satisfy deliberately: a team that means it can suppress
DC001 for that repo via `.devcontainergapignore` with a one-line comment
recording why. The tool's job is to force that to be a visible, reviewed
decision rather than a silent default.

## Why DC002 (docker.sock) has no escape valve built into detection logic

Unlike `privileged`, there is no "safer" way to grant a container the Docker
socket short of a docker-proxy/socket-proxy layer that inspects and limits
which Docker API calls are allowed — devcontainergap does not attempt to
detect the presence of such a proxy (e.g. a `docker-socket-proxy` sidecar in
a referenced compose file), since that's a deployment-topology judgment call
outside a single devcontainer.json's parseable fields. A team using a proxy
correctly should suppress DC002 via `.devcontainergapignore` with that
context recorded, same as `privileged`.

## Why DC003's capability list is short and named, not "any cap-add"

`--cap-add` covers dozens of Linux capabilities, most of which are
routine and low-risk (`NET_ADMIN` for network-namespace tooling,
`NET_RAW` for ping/traceroute in a minimal image, etc.). Flagging every
`--cap-add` would produce constant noise and get muted wholesale. DC003
instead flags only `--cap-add=ALL` (unconditionally dangerous — it grants
every capability, including ones with no legitimate dev-tooling use) and two
specific capabilities with an established track record in container-escape
research: `SYS_ADMIN` (broad kernel-level control: mount namespaces, cgroup
manipulation, and the single most commonly abused capability in known
container-breakout techniques) and `SYS_PTRACE` (process introspection
across the container boundary, legitimately used by debuggers/profilers but
also a stepping stone for process injection). This is a deliberately short,
auditable list traded off against completeness — extending it to
CIS-Docker-Benchmark's full "unnecessary capabilities" list is a reasonable
v0.2 candidate, not a v0.1 goal.

## Why DC004 only fires when the Dockerfile is resolvable

devcontainergap will not guess whether a base image defaults to a non-root
user when it can't see the Dockerfile at all (e.g. `image:` used directly
instead of `build.dockerfile`, or the referenced Dockerfile path doesn't
resolve). Many well-maintained base images (e.g. Microsoft's own
`mcr.microsoft.com/devcontainers/*` image family) already default to a
non-root user baked into the image itself, and flagging every such
`devcontainer.json` "root by default" without evidence would be a false
positive devcontainergap has no way to justify from the file it was given.
DC004 is intentionally conservative: it only fires when a Dockerfile *was*
resolved and *confirmed* to lack a `USER` instruction.

### The Dockerfile `USER` check is a line-oriented instruction scan

`dockerfileHasUserInstruction` looks for a line whose first whitespace-
delimited token is `USER` (case-insensitive), skipping blank lines and `#`
comments. It does not track multi-stage `FROM ... AS build` boundaries (a
`USER` instruction in an earlier, unused build stage would still count as
"present"), and does not evaluate `ARG`/`ENV`-conditioned logic. This is a
deliberate precision/recall tradeoff: false negatives here (missing a `USER`
that genuinely applies to the final stage under an unusual layout) are
judged less harmful than the complexity of a full multi-stage-aware
Dockerfile parser for what's meant to be a single, cheap signal.

## The compose-file check is a best-effort line scan, not a YAML parser

For `dockerComposeFile`, devcontainergap does a plain-text, line-oriented
regex scan for `privileged: true` (via `composeHasPrivileged` in
`compose.go`) rather than a full YAML parse with service-boundary awareness.
This is a deliberate scope decision to avoid pulling in a YAML dependency
for a single-file, multi-container case that's explicitly secondary to the
primary `devcontainer.json` check:

- It does **not** identify *which* compose service the `privileged: true`
  belongs to — only that the referenced file contains it somewhere.
- It does **not** resolve Compose `include:`/multi-file overlays, `extends:`,
  or environment-variable interpolation (`${SOME_VAR}`).
- It does **not** check the compose file for docker.sock mounts or
  dangerous capabilities — only `privileged: true`, the single highest-
  severity, structurally simplest signal to catch reliably with a line scan.
- A YAML anchor/alias (`<<: *base`) that itself sets `privileged: true`
  elsewhere in the file will not be traced back to services that reference
  it — only a literal `privileged: true` line is matched.

This is documented, not silent: teams with a more complex multi-container
setup should treat devcontainergap's compose coverage as a bonus signal, not
a replacement for a dedicated Compose security linter (DCLint,
compose-lint) run against the full compose file separately.

## JSONC handling

`devcontainer.json` is specified as JSONC (JSON with Comments): line (`//`)
and block (`/* */`) comments, plus trailing commas, are both permitted by
the tooling that actually reads it (VS Code, the Dev Container CLI).
`jsonc.go`'s `stripJSONC` is a single-pass byte scanner that:

- Tracks whether it's inside a string literal (respecting `\"` escapes) so a
  `//` or trailing comma *inside* a string value is left untouched.
- Replaces comment bytes with spaces rather than deleting them, preserving
  line numbers and byte offsets — needed so `rules.go`'s line-number lookups
  (used both for finding line numbers and inline ignore-comment placement)
  stay accurate against the *original* file.
- A second pass (`stripTrailingCommas`) removes a comma immediately
  preceding a `}` or `]` (ignoring intervening whitespace), which
  `encoding/json` otherwise rejects.

This is a deliberately lightweight approach — not a full JSONC/JSON5 parser
— chosen to avoid a dependency for a transformation this narrow. It has not
been fuzzed against the entire JSONC grammar (e.g. a `/*` sequence inside an
already-broken/unterminated string would be mishandled), which is an
acceptable tradeoff for a file format edited almost exclusively by IDEs that
themselves produce well-formed JSONC.

## The ignore mechanism's honest limits

- **Inline (`// devcontainergap:ignore [CODES]`)** is a JSONC comment placed
  on the same line as, or the line immediately above, the finding's anchor
  line. It only applies to findings that have a resolvable anchor line
  (DC001–DC003 always do; DC004 does not, since "absence of `remoteUser`"
  has no single line to anchor to — use `.devcontainergapignore` for DC004).
- **Repo-wide (`.devcontainergapignore`)** is looked up only in the
  directory containing `devcontainer.json` and its immediate parent — it
  does not walk further up toward a repo root. One code per line; `#`
  starts a trailing comment.
- Both mechanisms suppress by *code*, not by specific finding instance —
  there's no way to ignore "this one `--cap-add=SYS_ADMIN` but not another
  one elsewhere in the same file" via `.devcontainergapignore`; use the
  inline form for that granularity.

## Deliberate non-goals for v0.1

- **No multi-file Compose overlay resolution** (see above).
- **No Docker Compose service-level attribution** for the compose
  `privileged` check — file-level only.
- **No network/daemon access.** devcontainergap reads files only; it never
  invokes `docker` or talks to a running daemon, keeping it usable in CI
  without Docker available at all.
- **No `features` array inspection.** Dev Container Features
  (`"features": {...}`) can themselves configure privileged behavior (e.g.
  the official `docker-in-docker` Feature sets `privileged` via its own
  `runArgs` injection at build time, invisible to a static read of
  `devcontainer.json`). devcontainergap only sees what's declared directly
  in the file it's given — a Feature-injected `privileged` is out of scope
  for v0.1 and not something a purely static devcontainer.json read could
  detect without executing the Feature's install script.
