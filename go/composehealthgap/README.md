# composehealthgap

Find the Docker Compose `depends_on` / `healthcheck` gap before it costs you a
retry-loop in production.

Compose's default `depends_on` (and `condition: service_started`) only waits
for a dependency's container **process** to start — not for it to actually be
ready to serve traffic. Compose's long-form `depends_on` supports
`condition: service_healthy`, which waits for a dependency's `healthcheck` to
pass, but it's easy to add a `healthcheck` to a service and forget to update
every dependent's `depends_on` entry to actually use it. Compose then reports
everything "up" while your app container is mid-retry-loop against a database
that's still initializing. composehealthgap makes that a deterministic,
CI-friendly check instead of a manual code-review chore.

## What it checks (v0.1)

- **CH001** (blocker) — a service's `depends_on` references a dependency that
  *has* an active (non-disabled) `healthcheck`, but the entry doesn't use
  `condition: service_healthy` (short-form, or explicit
  `condition: service_started` / `condition: service_completed_successfully`).
  The healthcheck exists; nothing waits on it.
- **CH002** (warning) — a service's `depends_on` references a dependency with
  **no** healthcheck at all, and that dependency's image looks like a common
  backing service (`postgres`, `mysql`, `mariadb`, `redis`, `mongo`,
  `rabbitmq`, `elasticsearch`, `kafka`). Lower confidence: not every
  dependency needs a healthcheck, and this is image-name pattern matching,
  not semantic understanding — see [DETAILS.md](DETAILS.md).

## Install

```sh
go install github.com/jay-tank/composehealthgap@latest
```

## Usage

```sh
composehealthgap check docker-compose.yml
composehealthgap check .                    # looks for docker-compose.yml,
                                             # docker-compose.yaml, compose.yml,
                                             # or compose.yaml in a directory
composehealthgap check compose.yaml --json
composehealthgap check compose.yaml --strict  # also fail on CH002
```

Exit codes: `0` clean (or warnings only), `1` at least one CH001 blocker
finding (or any finding at all with `--strict`), `2` usage/IO/parse error. See
[docs/USAGE.md](docs/USAGE.md) for CI wiring.

## Scope

composehealthgap reads a single Compose file's `services:` map. It
understands both `depends_on` shapes (short-form list and long-form map with
`condition`) and whether a service's `healthcheck` block is present and not
explicitly `disable: true`. It does not evaluate a healthcheck's actual
`test` command for correctness, does not resolve `include:`/multi-file
Compose overlays, and does not talk to a running Compose project. It answers
one narrow, high-value question: *if this dependency has a healthcheck, is
anything actually waiting on it?*

## License

MIT — see [LICENSE](LICENSE).
