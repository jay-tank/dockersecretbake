# Usage

## CLI

```sh
devcontainergap check <devcontainer.json-or-dir> [--json] [--strict]
```

`<devcontainer.json-or-dir>` is either a direct path to a devcontainer.json
file, or a project directory — in which case devcontainergap looks for
`.devcontainer/devcontainer.json` first, then falls back to
`devcontainer.json` at that directory's root.

```sh
devcontainergap check .
devcontainergap check .devcontainer/devcontainer.json
devcontainergap check . --json
devcontainergap check . --strict
```

## Exit codes

| Code | Meaning                                                                 |
|------|---------------------------------------------------------------------------|
| 0    | No findings, or warnings only (without `--strict`)                        |
| 1    | At least one blocker finding (DC001/DC002), or any finding with `--strict` |
| 2    | Usage error, unreadable file, no devcontainer.json found, or invalid JSONC |

## CI wiring (GitHub Actions)

```yaml
- name: Check devcontainer.json for insecure defaults
  run: |
    go install github.com/jay-tank/devcontainergap@latest
    devcontainergap check .
```

Add `--strict` if the team wants DC003/DC004 warnings to also fail the
build.

## Interpreting findings

- **DC001** (`privileged: true`) — remove `"privileged": true` unless the
  dev container genuinely needs it (e.g. Docker-in-Docker development). If
  it's a deliberate choice, record why and suppress it:

  ```
  # .devcontainergapignore
  DC001  # docker-in-docker feature genuinely needs privileged mode
  ```

- **DC002** (docker.sock mounted) — remove the mount unless the container
  is meant to control the host's Docker daemon directly. Prefer a scoped
  docker-socket-proxy sidecar over a raw bind-mount where DinD-style access
  is genuinely required.

- **DC003** (dangerous `--cap-add`) — replace `--cap-add=ALL` with the
  specific capability actually needed, or drop `SYS_ADMIN`/`SYS_PTRACE` if
  they're not required. If they are (e.g. a debugger needs `SYS_PTRACE`),
  suppress with a comment recording why:

  ```jsonc
  "runArgs": [
    "--cap-add=SYS_PTRACE" // devcontainergap:ignore DC003 — needed by in-container debugger
  ]
  ```

- **DC004** (no remoteUser, no Dockerfile USER) — add either a `"remoteUser"`
  in devcontainer.json, or a `USER` instruction near the end of the
  Dockerfile, so the container doesn't run as root by default.

## Ignoring findings

Two mechanisms, chosen for the shape of the suppression:

1. **`.devcontainergapignore`** — one finding code per line, next to
   `devcontainer.json` (or its immediate parent directory). Suppresses that
   code repo-wide. `#` starts a trailing comment.

   ```
   DC003  # docker-in-docker feature intentionally adds SYS_ADMIN
   ```

2. **Inline JSONC comment** — `// devcontainergap:ignore` (optionally
   followed by a comma-separated code list) on the same line as, or the
   line immediately above, the relevant key. Suppresses only that specific
   occurrence.

   ```jsonc
   "privileged": true // devcontainergap:ignore DC001
   ```

   Inline ignores only apply to findings with a resolvable line (DC001,
   DC002, DC003) — DC004 has no single anchor line (it's about an
   *absence*), so use `.devcontainergapignore` for it instead.

## Known limitations

See [DETAILS.md](../DETAILS.md) for the full, honest list — in short:

- The Dockerfile `USER` check is a line-oriented instruction scan, not
  multi-stage-aware.
- The `dockerComposeFile` check is a best-effort line scan for
  `privileged: true` only — no service attribution, no multi-file overlay
  resolution, and no docker.sock/capability checks against the compose file.
- Dev Container **Features** that inject `privileged`/`runArgs` at install
  time are invisible to a static read of `devcontainer.json` and are out of
  scope for v0.1.
- `.devcontainergapignore` is looked up only next to `devcontainer.json` and
  its immediate parent directory — it does not walk further up a repo tree.
