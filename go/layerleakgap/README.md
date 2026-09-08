# layerleakgap

A static Dockerfile (and GitHub Actions build-step) analyzer that traces
whether a secret-shaped `ARG` actually flows into a `RUN` instruction in the
same build stage — the classic "I deleted the file so it's fine" footgun.
Docker layers are append-only diffs: a later `RUN rm` or a discarded
multi-stage build does **not** remove a secret that an earlier layer already
baked in. It is still recoverable via `docker history --no-trunc` or by
extracting the layer, forever.

```
$ layerleakgap scan ./Dockerfile
Found 1 finding(s):

  [LL001] (blocker) Dockerfile:7: ARG NPM_AUTH_TOKEN (declared at line 3) is
  referenced inside this RUN instruction, which bakes its resolved value
  into this layer's history permanently — recoverable via `docker history
  --no-trunc <image>` or by extracting this layer, even if a later
  instruction deletes the file it was written to or a later stage never
  copies from this one. Use `RUN --mount=type=secret,id=npm_auth_token` to
  consume it without persisting it into the layer.
```

## Why this exists

This is a well-known, decade-old Docker footgun, but it's still extremely
common in real pipelines. Where it's *not* well covered by existing
tooling: `hadolint`'s `DL3064` flags a secret-shaped `ARG`/`ENV`
**default value written in the Dockerfile source**, but it does not trace
whether that ARG is then *used inside a `RUN` command* — the step that
actually bakes a build-time-supplied value (passed via `--build-arg`, never
visible in the Dockerfile source at all) into a permanent layer. Generic
secret scanners (TruffleHog, Gitleaks) scan file/git content for
secret-shaped strings, not Dockerfile build semantics — they have no notion
of "this ARG flows into this RUN, so it is now part of an image layer".
Image scanners (Trivy, Grype, Docker Scout) scan the final built image for
CVEs, not the Dockerfile's build-time data flow.

This tool fills specifically that gap: **ARG → RUN dataflow tracing**, not
another pass over `ENV`/`ARG` default values. See [DETAILS.md](DETAILS.md)
for the full research writeup, comparison, and — importantly — the honest
limits of what this tool's scope does and does not cover.

A companion package in this catalog, [`dockersecretbake`](../dockersecretbake),
covers the sibling case: a secret-shaped literal value baked directly into
an `ENV`/`ARG` default in the Dockerfile source. `layerleakgap` deliberately
does **not** re-implement that check — use `dockersecretbake` alongside it
for that coverage; `layerleakgap`'s whole reason to exist is the ARG → RUN
dataflow case `dockersecretbake` explicitly disclaims.

## Install

```bash
go install github.com/jay-tank/layerleakgap@latest
```

Or build from source:

```bash
git clone https://github.com/jay-tank/layerleakgap
cd layerleakgap
CGO_ENABLED=0 go build -o layerleakgap .
```

## Usage

```bash
layerleakgap scan <Dockerfile|directory> [--json] [--strict]
```

- `<Dockerfile|directory>` — a single Dockerfile, a directory containing one
  (including multi-stage builds), or a project root containing
  `.github/workflows/*.yml` — all are scanned; whichever exist are checked.
- `--json` — machine-readable output for CI.
- `--strict` — also fail (exit 1) when only warning-level findings
  (`LL003`/`LL004`) are present.

See [`docs/USAGE.md`](docs/USAGE.md) for full flag/exit-code documentation
and CI examples, and [`DETAILS.md`](DETAILS.md) for the detection rules,
the research pass, and the heuristic's known limits.

## Findings

| Code | Severity | Meaning |
| --- | --- | --- |
| LL001 | blocker | A secret-shaped `ARG` is referenced inside a `RUN` in the same stage — bakes into that layer |
| LL003 | warning | A `RUN` writes a secret-shaped variable to a file or a curl/wget command line (lower confidence) |
| LL004 | warning | A GitHub Actions step runs `docker build --build-arg <SECRET>=...` |

The one pattern that is correct and must never be flagged:
`RUN --mount=type=secret,id=...` — Docker BuildKit's real secret-mount
feature, which does not persist into the built layer.

## Ignoring a finding

- Add a line to a `.layerleakgapignore` file next to the Dockerfile: either
  a bare code (`LL003`) to ignore that code everywhere, or a
  `<file>:<line>` pair to ignore one specific finding.
- Or add an inline `# layerleakgap:ignore` comment on the flagged line
  itself.

## Exit codes

- `0` — clean, or only warnings present without `--strict`
- `1` — at least one `LL001`, or (with `--strict`) any warning
- `2` — usage error (path not found, no Dockerfile/workflow found, unreadable file)

## License

MIT — see [LICENSE](LICENSE).
