# Example

```sh
go run . check examples/sample-compose.yaml
```

Expected output:

```
Found 2 depends_on/healthcheck gap(s):

  [CH001] (blocker) api -> db: service "api" depends_on "db" which has a healthcheck, but the dependency uses short-form depends_on (implicitly service_started) — it never waits for "db" to actually become healthy
  [CH002] (warning) api -> cache: service "api" depends_on "cache" (image "redis:7" looks like a backing service) but "cache" has no healthcheck defined at all — depends_on can only wait for the container to start, not for it to be ready
```

`migrate` correctly uses `condition: service_healthy` against `db`, so no
finding is raised for that dependency. `api`'s dependency on `migrate` itself
also raises nothing: `migrate` has no healthcheck and its image doesn't match
any of composehealthgap's backing-service name patterns, so there's nothing
to flag.

Exit code is `1` (CH001 present). Running with `--strict` makes CH002 alone
also exit non-zero.
