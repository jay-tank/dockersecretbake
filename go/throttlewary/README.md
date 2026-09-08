# throttlewary

Find sensitive endpoints (login, password-reset, OTP-verify, signup, OTP-send)
that have no visible rate-limiting applied.

A login form, password-reset endpoint, or OTP-verification handler with no
rate limit lets an attacker try unlimited passwords/reset tokens/OTP codes —
brute-force and credential-stuffing risk. A signup or OTP-send endpoint with
no rate limit lets an attacker (or a bug) trigger unlimited signups or
SMS/email sends — cost and spam risk. This is a well-known gap, but nothing
scans your source for *specific unprotected sensitive routes* the way a
linter scans for a specific bug pattern; see [DETAILS.md](DETAILS.md) for the
prior-art check. throttlewary does exactly that, across four frameworks, as
a small offline CLI you can gate CI on.

## What it checks (v0.1)

- **RL001** (blocker) — a **login**, **password-reset**, or
  **OTP-verify/2FA-verify** route has no rate-limiting construct detected
  anywhere in the same file. These are the highest-risk category: a
  brute-forceable secret with no throttling.
- **RL002** (warning) — a **signup/registration** or **OTP-send** route has
  no rate-limiting construct detected. Still worth flagging, but a notch
  lower severity since abuse here is more about cost/spam than direct
  credential compromise. Pass `--strict` to also fail the build on RL002.

## What it scans

throttlewary recognizes sensitive route registrations and their paired
rate-limiter construct via text/regex pattern matching (not an AST) across:

| Framework | Route recognized | Rate-limit construct recognized |
|-----------|-------------------|----------------------------------|
| Express (Node/JS/TS) | `app.get/post/...('/path', ...)`, `router.get/post/...('/path', ...)` | `express-rate-limit`'s `rateLimit(...)` passed as route middleware, inline or via `app.use('/prefix', limiter)` |
| Flask (Python) | `@app.route('/path')` / `@bp.route('/path')` | Flask-Limiter's `@limiter.limit(...)` decorator stacked on the same function |
| Django (Python) | `path('...', view)` / `re_path(...)` in a `urls.py`-shaped file | django-ratelimit's `@ratelimit(...)` decorator anywhere in the same file (low confidence — see below) |
| Rails (Ruby) | `post '/path'`, `get '/path'`-shaped route DSL in a `routes.rb`-shaped file | rack-attack `throttle(...)` mentioning a matching path fragment, or a `before_action` custom throttle (low confidence — see below) |

A sensitive route is recognized by its path string and/or handler/view
function name matching (case-insensitive): `login`, `password-reset` /
`forgot-password` / `reset-password`, `signup` / `register`, `otp`, `verify`,
`2fa`.

**Django and Rails detection is intentionally lower confidence**: real
projects almost always define the rate-limit decorator/config in a
*different* file (`views.py` for Django, `config/initializers/rack_attack.rb`
for Rails) than the one the route is declared in, and throttlewary only
cross-references within a single file. Findings for these two frameworks are
marked `"confidence": "low"` in `--json` output and carry a note in the text
message — see [DETAILS.md](DETAILS.md) for the full honest scope boundary.

## Install

```sh
go install github.com/jay-tank/throttlewary@latest
```

## Usage

```sh
throttlewary scan ./src
throttlewary scan ./src --json
throttlewary scan ./src --strict   # also fail on RL002 warnings
```

Exit codes: `0` clean (including zero sensitive routes found — an
informational, non-error result), `1` at least one RL001 blocker (or an
RL002 warning with `--strict`), `2` usage/IO error. See
[docs/USAGE.md](docs/USAGE.md) for CI wiring and worked examples.

## Scope

throttlewary reads plain source files under a directory (skipping `.git`,
`node_modules`, `vendor`, `__pycache__`) and looks for rate-limiting applied
**in the same file** as the route registration. It does not parse an AST,
does not follow imports across files, and does not know about rate limiting
applied at an API gateway, reverse proxy, or a completely separate config
file outside the scanned source tree. A route mounted with a
dynamically-constructed path (built from a variable or string concatenation,
not a literal) is also invisible to it. See [DETAILS.md](DETAILS.md) for the
full list of known limitations.

## License

MIT — see [LICENSE](LICENSE).
