# devcontainergap

Find insecure defaults in a `.devcontainer/devcontainer.json` before they end
up on a contributor's laptop.

Dev Container tooling (VS Code, GitHub Codespaces, JetBrains Gateway) has
made spinning up a preconfigured dev environment a one-click operation — and
that speed makes it easy to accumulate insecure defaults in
`devcontainer.json` itself: a `privileged: true` copied from a Stack Overflow
answer, a docker.sock bind-mount left over from a Docker-in-Docker
experiment, a broad `--cap-add` nobody circled back to justify. Security
scanning attention has mostly gone to the container's *built image*
(Trivy/Grype scan what ships), not the *devcontainer.json configuration*
itself — a separate trust boundary, since a dev container commonly runs on
the actual developer's machine with the actual developer's file mounts and
SSH-agent forwarding. devcontainergap is a small, static, zero-config CLI
that closes that specific gap. See [DETAILS.md](DETAILS.md) for what else
exists and what devcontainergap deliberately doesn't cover.

## What it checks (v0.1)

- **DC001** (blocker) — `"privileged": true` in `devcontainer.json`, or
  `privileged: true` found in a referenced `docker-compose.yml` service.
- **DC002** (blocker) — `/var/run/docker.sock` bind-mounted into the
  container, via either the `mounts` array (short- or long-form) or the
  legacy `runArgs: ["-v", "/var/run/docker.sock:..."]` shape.
- **DC003** (warning) — `runArgs` contains `--cap-add=ALL` or a specific
  dangerous capability (`SYS_ADMIN`, `SYS_PTRACE`) without a documented
  justification.
- **DC004** (warning) — no `remoteUser` set in `devcontainer.json`, *and*
  the Dockerfile it references (via `build.dockerfile`) has no `USER`
  instruction — the container defaults to running as root.

## Install

```sh
go install github.com/jay-tank/devcontainergap@latest
```

## Usage

```sh
devcontainergap check .                          # looks for
                                                  # .devcontainer/devcontainer.json,
                                                  # falls back to ./devcontainer.json
devcontainergap check .devcontainer/devcontainer.json
devcontainergap check . --json
devcontainergap check . --strict                  # also fail on warnings
```

Exit codes: `0` clean (or warnings only), `1` at least one blocker (or any
finding at all with `--strict`), `2` usage/IO/parse error. See
[docs/USAGE.md](docs/USAGE.md) for CI wiring, the ignore mechanism, and how
to interpret each finding.

## Ignoring a finding

Repo-wide, by code, via a `.devcontainergapignore` file next to
`devcontainer.json`:

```
DC003  # docker-in-docker feature intentionally adds SYS_ADMIN
```

Or inline, via a JSONC comment on the same line as (or the line immediately
above) the relevant key:

```jsonc
"privileged": true // devcontainergap:ignore DC001
```

## Scope

devcontainergap parses `.devcontainer/devcontainer.json` (tolerant of JSONC
comments and trailing commas), the Dockerfile it references via
`build.dockerfile`, and does a best-effort line scan of a
`dockerComposeFile`-referenced compose file for `privileged: true`. It does
not resolve multi-file Compose overlays, does not evaluate Dockerfile build
stages/ARGs, and does not talk to a running Docker daemon — see
[DETAILS.md](DETAILS.md) for the full, honest list of what's out of scope
and why `privileged: true` is sometimes a deliberate, legitimate choice
(e.g. Docker-in-Docker development) rather than a bug.

## License

MIT — see [LICENSE](LICENSE).
