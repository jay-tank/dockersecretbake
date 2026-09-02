# dockersecretbake

A static Dockerfile analyzer that flags `ENV` and `ARG` instructions
assigning secret-looking values — values that get **permanently baked into
the built image's layer history**, recoverable via `docker history
--no-trunc` or by extracting any intermediate layer, no matter what a later
instruction in the Dockerfile does.

```
$ dockersecretbake scan ./Dockerfile
Found 1 finding(s):

  [DB001] (blocker) Dockerfile:3: ENV DB_PASSWORD bakes a secret-shaped value
  directly into the image's layer history — it WILL be recoverable via
  `docker history --no-trunc <image>` (and from any intermediate layer via
  `docker save`/`docker export`) forever, even if a later instruction unsets
  it, removes a file that held it, or a later multi-stage FROM never copies
  it forward. Use a build secret (`RUN --mount=type=secret`) or an
  orchestrator-level secret instead.
```

## Why this exists

`RUN unset SECRET` or `RUN rm /tmp/creds` in a later instruction does **not**
remove the secret from the image. Docker layers are append-only diffs; a
later layer that deletes a file only hides it in the *final* filesystem
view. The bytes are still sitting in the earlier layer, and anyone with the
image (`docker save`, `docker pull` + inspect, a registry with pull access)
can extract it. For `ENV`/`ARG` specifically, it's even easier — no
extraction needed, `docker history --no-trunc <image>` prints every
`ENV`/`ARG` value straight from the image metadata.

This tool catches that pattern **before any build happens**, by reading the
Dockerfile source itself.

## Install

```bash
go install github.com/jay-tank/dockersecretbake@latest
```

Or build from source:

```bash
git clone https://github.com/jay-tank/dockersecretbake
cd dockersecretbake
CGO_ENABLED=0 go build -o dockersecretbake .
```

## Usage

```bash
dockersecretbake scan <Dockerfile|directory> [--json] [--strict]
```

- `<Dockerfile|directory>` — a single Dockerfile path, or a directory
  containing one or more files that look like Dockerfiles (`Dockerfile`,
  `Dockerfile.prod`, `app.dockerfile`, etc.), including multi-stage builds.
- `--json` — machine-readable output for CI.
- `--strict` — also fail (exit 1) when only warnings (`DB002`) are present.

See [`docs/USAGE.md`](docs/USAGE.md) for full flag/exit-code documentation
and CI examples, and [`DETAILS.md`](DETAILS.md) for the detection rules,
the heuristic's known limits, and an honest comparison against hadolint,
Trivy, and Docker Scout.

## Findings

| Code | Severity | Meaning |
| --- | --- | --- |
| DB001 | blocker | `ENV` with a secret-shaped value baked into the Dockerfile |
| DB002 | warning | `ARG` with a secret-shaped *default* value baked into the Dockerfile |

## Exit codes

- `0` — clean, or only warnings present without `--strict`
- `1` — at least one `DB001`, or (with `--strict`) at least one `DB002`
- `2` — usage error (path not found, no Dockerfile found, unreadable file)

## License

MIT — see [LICENSE](LICENSE).
