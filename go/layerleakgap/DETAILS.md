# Details

## The bug this catches

Docker images are a stack of read-only layers, one per `RUN`/`COPY`/`ADD`
instruction (plus metadata-only layers for `ENV`/`ARG`/etc.). Layers are
**additive diffs**, never destructive rewrites. If layer 3 writes a file
and layer 5 deletes it, the bytes from layer 3 are still sitting in the
image — `docker save`, a registry pull, or `docker history --no-trunc`
still exposes them. Deleting a file, unsetting a variable, or discarding a
build stage in a later instruction does **not** remove what an earlier
layer already baked in.

The specific pattern this tool traces: a Dockerfile declares
`ARG SOME_TOKEN` (no default — the safe, intended way to receive a secret
at build time via `--build-arg`), and then a `RUN` instruction in the
*same build stage* references `$SOME_TOKEN` — e.g. to write it to a config
file, pass it to a CLI flag, or interpolate it into a command. The moment
that happens, the resolved value is committed into that `RUN`'s layer,
permanently, regardless of anything that happens afterward: a later
`rm` of the file it was written to, a later stage that never
`COPY --from=` that stage, none of it un-bakes the value from the layer
that already has it.

## Research pass: is this already solved?

Two targeted searches, not a deep audit:

1. **"hadolint secret in docker layer detection ARG password RUN"** —
   hadolint has `DL3064` ("sensitive data in ARG or ENV"), which flags a
   secret-shaped **default value written directly in the Dockerfile
   source** for an `ARG`/`ENV`. It does not trace whether an `ARG`'s
   *resolved value* (which may come entirely from `--build-arg` at build
   time and never appear in the Dockerfile source at all) gets referenced
   inside a `RUN` instruction. That is precisely the gap: a Dockerfile can
   pass hadolint cleanly (`ARG SOME_TOKEN` with no default — correct,
   flagged nowhere) while still baking the secret into a layer the moment
   a `RUN` uses it.

2. **"docker build ARG secret leak static analysis tool dataflow ARG to
   RUN"** — results (Xygeni, Docker's own `SecretsUsedInArgOrEnv` build
   check, pythonspeed.com writeups, TruffleHog's container-secrets blog)
   all describe the *general problem* well and consistently recommend
   `--mount=type=secret` as the fix, but the tooling that exists checks
   either: (a) `ENV`/`ARG` default values in source (same class as
   hadolint `DL3064`/Docker's own build check), or (b) the *built image's*
   filesystem/layers after the fact (secret scanners, image scanners) —
   neither traces the Dockerfile's build-time data flow from `ARG`
   declaration to `RUN` usage *before* a build ever happens.

**Conclusion: this is a genuine, still-open gap** — specifically the
ARG→RUN dataflow trace, distinct from (and not covered by) the
default-value check that hadolint and Docker's own build checks already
do well. This tool does not try to replace those checks; `LL002` reimplements
the equivalent of the default-value check for completeness in one binary,
but `LL001` (the ARG→RUN trace) is the actual novel contribution.

## Detection rules (v0.1 scope)

- **LL001** (blocker): a secret-name-pattern `ARG` (see the marker list in
  `rules.go` — `*_TOKEN`, `*_SECRET`, `*_PASSWORD`, `*_KEY`, `*_AUTH`,
  `*_CREDENTIAL`, etc.) is referenced (`$NAME` or `${NAME}`) inside a `RUN`
  instruction in the *same build stage*, and that `RUN` does not use
  `--mount=type=secret`. Stage boundaries are tracked by counting `FROM`
  instructions in source order.
- **LL002** (blocker): an `ENV` instruction sets a value that is either (a)
  a non-trivial literal for a secret-name-pattern key, or (b) shaped like a
  raw secret regardless of key name — a long mixed-character token, or a
  well-known credential prefix (`ghp_`, `sk_live_`, `AKIA`, `xox[baprs]-`,
  etc.).
- **LL003** (warning, lower confidence): a `RUN` instruction references a
  secret-name-pattern variable *and* the command line looks like it writes
  to a file (`>`) or hits the network (`curl`/`wget`) — kept simple and
  intentionally not deduplicated against a full command parse, since
  reliably parsing arbitrary shell is out of scope here.
- **LL004** (warning): a GitHub Actions workflow step invokes
  `docker build --build-arg <SECRET_NAME>=<value>` — the same underlying
  bug reached through the CI invocation rather than the Dockerfile itself.
  This does not cross-reference the actual Dockerfile to confirm the ARG
  is used inside a `RUN` there (that would require resolving which
  Dockerfile the step builds and matching ARG names across files) — it's a
  standalone heads-up on the CI side, not a full dataflow proof the way
  LL001 is.

The safe pattern that must never be flagged: `RUN --mount=type=secret,id=...`.
This is Docker BuildKit's real secret-mount feature — the secret is
made available at `/run/secrets/<id>` only for the duration of that one
`RUN` step and is never written into the layer's filesystem diff or image
metadata. Any `RUN` line containing `--mount=type=secret` is excluded from
LL001 entirely.

## Known scope limits (read this before trusting a clean scan)

- **Discarded build stages are not automatically safe.** If a Dockerfile
  builds an intermediate stage that uses a secret and the final stage never
  `COPY --from=` it, the *final image* never contains that layer — but the
  **intermediate stage's own image still exists** as a pushable/pullable
  layer if it is itself pushed to a registry, or if BuildKit's remote cache
  export (`--cache-to`) is used. A discarded stage is not a private
  scratch space by default in every CI setup. This tool flags LL001
  regardless of whether the stage is later copied from, specifically
  because "it gets discarded" is not a reliable guarantee — don't read a
  clean scan as "provably safe," read it as "no *known* Dockerfile-level
  ARG→RUN or ENV pattern found."
- **Shell parsing is line/regex-based, not a real shell AST.** LL001's
  variable-reference detection (`$NAME`/`${NAME}`) will miss a secret
  passed through an intermediate shell variable rename
  (`RUN X=$SECRET_TOKEN; echo $X`) or built up via string concatenation in
  a way the regex doesn't recognize. It also does not evaluate conditional
  branches — a `RUN` that references the variable only inside an `if`
  branch that never executes at build time is still flagged.
  It also does not resolve exec-form `RUN ["sh", "-c", "..."]` shell
  argument arrays as thoroughly as shell-form — the raw text is still
  scanned for `$NAME` occurrences, but quoting differences between exec-
  and shell-form are not fully normalized.
- **LL002's "secret-shaped literal" heuristic is a heuristic.** A long
  random-looking string that happens to be a hash, a UUID, or a
  legitimately non-secret opaque identifier can false-positive. Use
  `.layerleakgapignore` or an inline comment for confirmed false positives.
- **LL004 does not cross-reference the Dockerfile.** It flags any
  `--build-arg` passing a secret-shaped name in a workflow step, regardless
  of whether the target Dockerfile actually uses that ARG unsafely (it
  might correctly forward it into `--mount=type=secret` via a separate
  mechanism, or the ARG might be entirely unused). Treat LL004 as "verify
  this," not "this is definitely wrong" — hence warning, not blocker.
- **No COPY/ADD content scanning.** A secret baked into a file that is
  then `COPY`'d in from build context (rather than generated by a `RUN`)
  is out of scope — that's a job for a git/file secret scanner
  (TruffleHog, Gitleaks), not this tool.
- **Single ARG/ENV assignment per line is fully supported**, including the
  multi-assignment form (`ENV A=1 B=2`) and legacy `ENV key value` form;
  continuation lines (`\` at end of line) are joined before parsing.

## Comparison summary

| Tool | Checks Dockerfile ARG→RUN dataflow | Checks ENV/ARG literal defaults | Checks built image content | Checks CI build-arg invocations |
| --- | --- | --- | --- | --- |
| hadolint (`DL3064`) | No | Yes | No | No |
| Docker build checks (`SecretsUsedInArgOrEnv`) | No | Yes | No | No |
| Trivy / Grype / Docker Scout | No | No | Yes (CVEs, some secret scanning) | No |
| TruffleHog / Gitleaks | No | No (regex over file/git content, not build semantics) | Sometimes (image filesystem scan) | No |
| `dockersecretbake` (this catalog) | No (explicitly out of scope, documented in its own DETAILS.md) | Yes | No | No |
| `layerleakgap` | **Yes** | Yes (LL002) | No | Yes (LL004, standalone) |
