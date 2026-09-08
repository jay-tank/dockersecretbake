# Usage

## CLI

```sh
throttlewary scan <source-dir> [--json] [--strict]
```

`<source-dir>` is walked recursively; `.git`, `node_modules`, `vendor`, and
`__pycache__` directories are skipped automatically. No second input file is
needed — unlike a flag-state or config cross-reference tool, throttlewary
only needs your source tree, since both the sensitive route and its
rate-limiter construct (when present) are expected to live in the source
itself.

## Exit codes

| Code | Meaning                                                          |
|------|-------------------------------------------------------------------|
| 0    | No findings — including zero sensitive routes found at all (an informational, non-error result), or an RL002-only result without `--strict` |
| 1    | At least one RL001 blocker finding, or an RL002 finding when `--strict` is passed |
| 2    | Usage error: source directory missing or not a directory          |

## `--strict`

By default RL002 (signup/OTP-send) findings print but never fail the build —
only RL001 (login/password-reset/OTP-verify) does. Pass `--strict` to also
fail on RL002 alone, for teams that want zero tolerance on the lower-risk
category too:

```sh
throttlewary scan ./src --strict
```

## CI wiring (GitHub Actions)

```yaml
- name: Check for unprotected sensitive endpoints
  run: |
    go install github.com/jay-tank/throttlewary@latest
    throttlewary scan ./src
```

A non-zero exit fails the job on any RL001 blocker. Keep `--json` output as
a build artifact if you want to track RL002 warnings over time without
gating merges on them, or add `--strict` once your team is ready to block on
both.

## Interpreting findings

- **RL001** (login / password-reset / otp-verify) — add rate limiting to
  this route before shipping: `express-rate-limit` (Express),
  `@limiter.limit(...)` (Flask/Flask-Limiter), `@ratelimit(...)`
  (Django/django-ratelimit), or a `throttle(...)` rule (Rails/rack-attack).
- **RL002** (signup / otp-send) — same remediation, lower urgency; still
  worth doing to control cost/spam abuse.
- **`"confidence": "low"`** (Django and Rails findings) — verify manually
  before treating this as a real gap: the rate-limit decorator/config for
  these two frameworks conventionally lives in a *different* file
  (`views.py` for Django, `rack_attack.rb` for Rails) than the one
  throttlewary scanned. See [DETAILS.md](../DETAILS.md) for why.

## Try it against the bundled examples

```sh
git clone https://github.com/jay-tank/throttlewary
cd throttlewary
go run . scan examples/express-vuln    # RL001: /login, no limiter
go run . scan examples/express-clean   # clean: express-rate-limit applied
go run . scan examples/flask-vuln      # RL001: /login, no limiter
go run . scan examples/flask-clean     # clean: @limiter.limit applied
```

## Known limitation: same-file cross-referencing only

throttlewary only ever looks for a rate-limiting construct in the same file
as the route registration. Rate limiting applied at an API gateway, reverse
proxy, WAF, or (for Django/Rails specifically) a separate config/views file
is invisible to it — see DETAILS.md for the full honest scope boundary and
why Django/Rails findings are marked low confidence.
