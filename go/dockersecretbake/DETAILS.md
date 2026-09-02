# Details

## The mechanism this tool targets

Docker images are a stack of read-only layers. Each `RUN`/`COPY`/`ADD`
instruction that touches the filesystem creates a new layer as a diff
against the previous one. Layers are content-addressed and immutable once
built. If instruction N writes a secret to disk and instruction N+1 deletes
it, the final *view* of the filesystem (the union of all layers) no longer
shows the file — but the layer from instruction N still exists inside the
image, still contains the file, and is still extractable with `docker save
<image> | tar -x` or `docker export` on a running container from it. This is
long-documented, ordinary Docker behavior, not a bug.

`ENV` and `ARG` (with a default) are a sharper version of the same problem:
their values are stored as **image config metadata**, not as a filesystem
diff, so no deletion trick even applies. `docker history --no-trunc <image>`
prints every `ENV`/`ARG`-with-default value directly, in order, for the
lifetime of the image — including values later instructions never
reference again, and values from stages of a multi-stage build that are
never copied into the final `FROM`. (A `COPY --from=builder` only copies
filesystem contents forward between stages; it does not carry the earlier
stage's `ENV`/`ARG` metadata into the final image, but that earlier stage's
*own* intermediate image, if pushed/cached/exported anywhere in the build
pipeline — e.g. a layer cache in CI — still has it baked in.)

`dockersecretbake` reads Dockerfile source and flags `ENV`/`ARG` instructions
that assign a secret-shaped value, before any of this ever happens.

## Rules

### DB001 — `ENV` with a secret-shaped value (blocker)

Any `ENV key=value` (or legacy `ENV key value`, or `ENV k1=v1 k2=v2 ...`)
where the key looks secret-ish and the value looks like a real value (see
heuristic below). `ENV` values are unconditionally baked into the image the
moment the instruction runs — there's no equivalent of "just don't pass
`--build-arg`" to avoid it. That's why this is a blocker, not a warning.

### DB002 — `ARG` with a secret-shaped default value (warning)

Any `ARG key=default` (same key/value heuristic) — but **only when a
default is present**. A bare `ARG key` with no `=` is the standard,
intended way to receive a secret at build time via `--build-arg`, and is
never baked into the Dockerfile source or, if the build actually supplies
`--build-arg`, into the image's `ARG` history either — so it is explicitly
**not** flagged.

`ARG key=secret-looking-default` is downgraded to a warning rather than a
blocker for two reasons:

1. **It's conditional.** If every build of this Dockerfile passes
   `--build-arg` to override it, the default value is never actually baked
   into any image's history — only the *source file* exposes it (see
   below). A `DB001` `ENV`, by contrast, is unconditional: it always bakes
   in, on every build, no override possible.
2. **Lower confidence.** A default value on an `ARG` is sometimes
   deliberately a placeholder-looking-but-technically-real local-dev
   convenience value (e.g. a fixed test API key for a sandboxed dev
   service) rather than a production secret — the pattern is common enough
   that treating it as equally severe as a always-baked `ENV` would produce
   too many blocking false positives in real repos.

That said, `DB002` is still a real, easy-to-miss risk worth flagging by
default: the default value sits in plain text in the Dockerfile source
itself — visible on GitHub, in `git blame`, in any clone — even before a
single image is ever built, and if a build is ever run without
`--build-arg` (a very common accident — a new contributor, a changed CI
script, a local `docker build .`), the default is what gets baked in. Use
`--strict` to fail CI on `DB002` too once a codebase's ARGs are all
override-only.

## The value heuristic

A key is "secret-ish" if it case-insensitively contains any of: `PASSWORD`,
`SECRET`, `TOKEN`, `API_KEY`, `APIKEY`, `PRIVATE_KEY`, `ACCESS_KEY`, `AUTH`,
`CREDENTIAL`. This is a **substring** match, not a whole-word match, so it
also catches realistic composite names like `DB_PASSWORD`,
`STRIPE_SECRET_KEY`, `GITHUB_TOKEN`, and `AWS_ACCESS_KEY_ID`.

A value is treated as "real" (worth flagging) unless it is one of:

- **Empty.**
- **A known placeholder token** (case-insensitive, whole-value match):
  `xxx`, `xxxx`, `changeme`, `change_me`, `change-me`, `placeholder`,
  `todo`, `example`, `your_secret_here`, `your-secret-here`, `redacted`.
- **A pure build-time variable reference**: the *entire* value is
  `$NAME`, `${NAME}`, or `${NAME:-default}` — nothing else. A value that
  *mixes* a reference with literal text (e.g. `prefix-${VAR}-suffix`) is
  **not** treated as a pure reference and is still flagged, since the
  literal portion could itself be a real secret fragment.

### Known limits (false positives / false negatives), stated honestly

- **Substring key matching over-triggers on non-secret names that happen to
  contain a marker.** `AUTHOR_NAME`, `AUTH_MODE`, and
  `API_KEY_HEADER_NAME` all trip the `AUTH`/`API_KEY` substrings and get
  flagged even though none of them holds a credential. This is a
  deliberate false-positive-tolerant trade-off (favoring not missing real
  secrets over never flagging a clean line) — see `testdata/dockerfiles/legit-non-secret/`
  and the corresponding test for exactly what this looks like in practice.
  A future version could add an allowlist or require a stricter
  word-boundary match; v0.1 keeps the simpler, more paranoid substring
  check.
- **The value heuristic cannot know what's actually secret.** A version
  string, a hostname, or a non-secret constant assigned to a matching key
  name (e.g. `AUTH_MODE=oauth`) will be flagged if it isn't an exact
  placeholder match. Conversely, a genuinely secret value assigned to a
  key that doesn't contain any marker substring (e.g. `ENV DB_PW=...`,
  abbreviated past recognition) will not be flagged at all — key-name
  heuristics can never be complete.
- **No shell/variable evaluation.** This is a static text scan of the
  Dockerfile only; it does not resolve `ARG`-to-`ENV` chains, does not know
  what a referenced variable will actually contain at build time, and does
  not look inside `RUN` commands, `COPY --from`, secret mounts, or anything
  outside `ENV`/`ARG` instructions themselves. A secret passed via
  `RUN --mount=type=secret` (the recommended safe pattern) is correctly
  invisible to this tool because it never appears as an `ENV`/`ARG` value
  in the source.
- **Directory scanning is non-recursive by design**, matching how
  Dockerfiles are conventionally laid out (one or a few at a repo/service
  root, not nested arbitrarily deep) and keeping the tool's behavior
  predictable; point it at a specific subdirectory or file for a nested
  layout.

## Why line-based parsing, not a full Dockerfile AST

Dockerfile instruction syntax is simple: one instruction keyword per
logical line, `\` for line continuation, `#` for comments. This tool only
ever needs to recognize `ENV` and `ARG` instructions and split their
arguments into key/value pairs — it does not need to understand build
stages as a structure, shell-form vs. exec-form `RUN`/`CMD`, `COPY`/`ADD`
semantics, or anything else a full parser/AST library (e.g. BuildKit's
Dockerfile frontend parser) would provide. Given that narrow need, a
dependency on a full parser would be pure overhead — hence a straightforward
line-based scanner with explicit backslash-continuation handling and a
quote-aware key=value splitter. This mirrors the same pragmatic,
zero/minimal-dependency parsing approach used by the other static-analysis
packages in this workspace (e.g. `flagstale`, `netpolgap`).

## Comparison to existing tools (checked, not assumed)

This is not the first tool to look at secrets in `ENV`/`ARG`. Here is
exactly what was found, and exactly how `dockersecretbake` differs.

### hadolint (the most popular Dockerfile linter)

hadolint added **`DL3064`** ("ARG or ENV with sensitive data") as a rule:
sensitive data in `ARG` or `ENV` may be persisted in the container image
unintentionally, and the fix is to use build secrets instead — this is
materially the *same core idea* `dockersecretbake` is built around, and it
predates this tool. This is a genuine overlap, not a gap `dockersecretbake`
uniquely fills, and it should be stated plainly rather than glossed over.

Where `dockersecretbake` differs from hadolint's `DL3064` in practice:

- **Severity split.** hadolint's `DL3064` treats `ARG`/`ENV` sensitive-data
  hits as one rule/severity; `dockersecretbake` deliberately splits `ENV`
  (`DB001`, always-baked, blocker) from `ARG`-with-default (`DB002`,
  conditionally-baked, warning), on the reasoning documented above — this
  is a narrower, opinionated take rather than a broader one.
  hadolint is a general-purpose Dockerfile linter covering dozens of other
  rules (shell best practices, `apt-get` cache cleanup, `apt-get` pinning,
  `USER` presence, and so on: see hadolint's `DL3xxx`/`SC` rule families);
  `dockersecretbake` intentionally does exactly one thing.
- **Messaging.** `dockersecretbake`'s finding text spells out the
  `docker history --no-trunc` / layer-persistence mechanism explicitly in
  every finding, specifically to correct the common misconception that a
  later instruction can undo an earlier `ENV`/`ARG`. This is a
  documentation/UX difference, not a detection-capability difference.
- **Scope.** `dockersecretbake` only ever looks at `ENV`/`ARG`; hadolint
  covers the whole Dockerfile's best-practice surface. If a project already
  runs hadolint with `DL3064` enabled, `dockersecretbake` is largely
  redundant for this specific check — it exists as a minimal,
  single-purpose, zero-dependency alternative for a pipeline that wants
  just this one check without adopting a full linter (hadolint is written
  in Haskell and typically consumed as a container image, which is a
  heavier dependency than a single static Go binary in some pipelines),
  and as a companion project in this workspace's package set.

### Docker Scout

Docker Scout is a supply-chain/vulnerability tool centered on **built
images**: CVE scanning against SBOMs, base image recommendations,
policy evaluation. It does not perform Dockerfile-source-level `ENV`/`ARG`
secret-value detection as a first-class feature; its secret-related
capability, where present, operates on the built artifact, not the
Dockerfile text before any build runs.

### Trivy

Trivy's secret scanning applies its generic plaintext secret-detection
rules (regexes for AWS keys, private key headers, common token formats,
etc.) uniformly across whatever it's scanning — filesystem, git repo, image
— **including** a Dockerfile if pointed at one, since a Dockerfile is just
another text file to Trivy's secret scanner. This means Trivy *can*
incidentally catch some baked `ENV`/`ARG` secrets that match its generic
patterns, but:

- It's not `ENV`/`ARG`-instruction-aware — it doesn't know the layer/image
  metadata persistence mechanism specific to Docker, doesn't distinguish
  `ENV` from `ARG` severity, and doesn't special-case bare `ARG key` (no
  default) as safe the way `dockersecretbake` does.
  A bare `ARG key` line contains no value at all for a generic secret regex
  to match against, so Trivy wouldn't flag it either — but that's
  incidental to how generic pattern scanning works, not a deliberate
  Dockerfile-instruction-aware design choice.
- Trivy's core, primary use case for images is scanning the **built
  image's filesystem and known-secret patterns**, catching this class of
  issue after a build, alongside CVE scanning — not as a dedicated,
  Dockerfile-source, pre-build, key-name-heuristic check.

### Honest bottom line

The single most direct prior art is hadolint's `DL3064`, and this should be
acknowledged rather than framed as an undiscovered gap. `dockersecretbake`'s
reason to exist alongside it is: (1) a deliberately narrower, single-purpose,
zero-dependency Go binary rather than a full linter, (2) an opinionated
severity split between always-baked `ENV` and conditionally-baked `ARG`
defaults that hadolint's single rule doesn't make, and (3) finding messages
that explicitly teach the layer-persistence mechanism rather than just
naming the instruction. It is not a categorically novel detection capability
in the ecosystem — it's a smaller, more opinionated, differently-packaged
take on a check hadolint already ships.
