# Design details

## The gap

Missing rate limiting on sensitive endpoints is a well-documented risk
category — OWASP's API Security Top 10 has had an "unrestricted resource
consumption"/brute-force entry for years, and every rate-limiting library's
own README explains why you'd want `express-rate-limit`/Flask-Limiter/
django-ratelimit/rack-attack in the first place. What doesn't exist is a
small, dedicated static CLI that actually *scans your source* and tells you
*which specific sensitive endpoint* — this login route, this password-reset
route, this OTP-verify route — has no rate limiter visibly wired to it.

Researching adjacent tools and content before building this (September
2026):

- **express-rate-limit / Flask-Limiter / django-ratelimit / rack-attack
  themselves** — these are the libraries you'd apply, not scanners that tell
  you where you forgot to apply them. Using one is opt-in per route; nothing
  in these projects flags an endpoint that never got the decorator/
  middleware.
- **OWASP ZAP / Burp Suite (DAST)** — can *observe* a live target lacking
  rate limiting by sending repeated requests at runtime and watching for a
  429/lockout that never comes, but that's dynamic testing against a running
  target, not a static source-code scan you can run offline in CI on every
  PR before anything is deployed.
- **Semgrep / CodeQL community rule packs** — have rules for many
  injection/XSS/auth patterns, but no widely-used, pre-built rule set
  targeting "this specific route category (login/OTP/password-reset) has no
  rate-limiter construct in the same file" as a named, ready-to-run check;
  building the equivalent requires writing custom rules yourself.
- **General security-advice articles/blog posts** ("always rate-limit your
  login endpoint!") — plentiful, but text, not a tool. They tell you the
  practice matters; they don't scan your repository for you.
- **API gateway / WAF rate-limiting features (Cloudflare, AWS API Gateway,
  Kong, nginx `limit_req`)** — genuinely solve the runtime enforcement
  problem, often better than in-app middleware, but they are infrastructure
  config, not a static analyzer that tells you which *application* routes
  were left unprotected in the first place — and a route protected only at
  the gateway is, by design, invisible to any tool (including this one) that
  only reads application source. See "Known limitations" below.

**This workspace's own `callstorm` utility is not overlapping prior art.**
`callstorm` flags LLM API calls made inside a loop — an *outbound* call-rate
problem (you calling a third-party API too fast, risking cost/429s from
*them*). `ratelimitgap` flags the opposite direction entirely: *inbound*
HTTP endpoints you expose that have no rate limiting protecting *you* from
callers. They share the word "rate" and nothing else — different call
direction, different risk (brute-force/credential-compromise vs. cost/429
from an upstream), different detection target (LLM SDK call sites in a loop
vs. web-framework route registrations plus their paired rate-limiter
construct). No functional overlap.

The gap ratelimitgap fills: a small, offline, zero-dependency CLI that scans
Express/Flask/Django/Rails source for the specific, named category of
sensitive-route-with-no-rate-limiter, with a scriptable exit code for CI,
without requiring a live target, a paid SaaS scan, or hand-written Semgrep
rules.

## Why RL001 vs RL002

- **RL001 (blocker)** covers login, password-reset, and OTP-verify/2FA-verify
  — routes that gate a *secret* (a password, a reset token, an OTP code).
  Missing rate limiting here directly enables brute-force or
  credential-stuffing against that secret. This is unambiguous enough to
  fail a build on.
- **RL002 (warning)** covers signup/registration and OTP-send — routes where
  the abuse vector is cost and spam (fake accounts, SMS/email bombing via
  unlimited OTP-send calls) rather than direct compromise of an existing
  account. Real, worth flagging, but a notch lower severity; `--strict`
  promotes it to build-blocking for teams that want zero tolerance.

## How matching works (and its honest limits)

Each framework has its own scanner function in `scan.go`, all built the same
way: a small, fixed set of regexes over source read line-by-line — text
pattern matching, not an AST or type-checker, for any of the four
frameworks/languages.

### Sensitive-category detection

`rules.go`'s `categorize()` runs an ordered set of case-insensitive regex
checks against the combined route path + handler/view function name:
`login` → highest priority, then `password-reset`/`forgot-password`/
`reset-password`, then `otp`+`verify`/`2fa` combinations and bare `2fa`/
`verify` (assumed to mean OTP/2FA verification, per this tool's documented
grouping — a bare `/verify` route that verifies something unrelated to OTP
would be a false positive under this assumption), then `signup`/`register`,
then bare `otp` (assumed to mean OTP-send once verify/2FA context is ruled
out). A route matching none of these patterns produces no route/finding at
all — ratelimitgap is silent on ordinary routes by design.

### Express

`scanExpressFile` matches `app.<method>('/path', ...)` / `router.<method>
('/path', ...)` with a string-literal path. It then does two things per
file: (1) collects every identifier assigned from a `rateLimit(...)` call
(the `express-rate-limit` factory), and (2) collects every `app.use('/prefix',
<limiterVar>)` mount referencing one of those identifiers. A route is marked
rate-limited if a known limiter identifier appears as a standalone token
anywhere in its captured registration statement (so `app.post('/login',
loginLimiter, handler)` is caught even when the call spans multiple lines),
**or** if its path starts with a prefix mounted via `app.use` with a known
limiter.

**Known false negatives**: a path built dynamically (template literal with
an interpolated variable, string concatenation, an imported path constant)
is never matched — only string literals are. A limiter applied via a
middleware array variable (`app.post('/login', [loginLimiter, validate],
handler)`) is still caught by the same-statement substring check as long as
the identifier name appears literally in the statement text.

### Flask

`scanFlaskFile` matches `@<anything>.route('/path')` and then walks the
contiguous decorator block around that line — both upward and downward —
until it hits the `def`/`async def` line, since real code stacks
`@limiter.limit(...)` either above or below `@app.route(...)` depending on
project style. It flags the route as rate-limited if any decorator line in
that block matches `@<anything containing "limiter">.limit(...)`.

**Known false negative**: a limiter applied via a class-based view
(Flask-RESTful `Resource.decorators = [limiter.limit(...)]`) or via a
`before_request` hook scoped by URL prefix rather than a per-route decorator
is not recognized — only the direct `@limiter.limit(...)` decorator shape is.

### Django

`scanDjangoFile` only runs on files literally named `urls.py` (case
insensitive), matching `path(...)`/`re_path(...)` calls with a string
literal path and a view reference. **This is the framework with the most
honest limitation to state plainly**: in essentially every real Django
project, the view function — and therefore any `@ratelimit(...)` decorator
protecting it — lives in `views.py`, a completely different file from
`urls.py`. Because ratelimitgap's rate-limit check is same-file only, it
checks whether `@ratelimit(` appears *anywhere* in the `urls.py` file itself
(which it normally will not), meaning **most real Django projects will
report RL001/RL002 on every sensitive route found this way, whether or not
the view is actually rate-limited in `views.py`.** Every Django finding is
marked `"confidence": "low"` for exactly this reason. Treat a Django finding
as "go check the view function in views.py", not as proof of a real gap.

### Rails

`scanRailsFile` only runs on files whose basename contains "routes" (i.e.
`routes.rb`-shaped), matching `get/post/put/patch/delete '/path'`-shaped DSL
calls. It looks for a `rack-attack`-shaped `throttle('name', ...)` block in
the same file whose name mentions a fragment of the route's path, or a
`before_action` combined with `rate_limit`/`throttle` wording anywhere in the
file, as a best-effort signal. **Same honest caveat as Django**: rack-attack
configuration is conventionally kept in
`config/initializers/rack_attack.rb`, not `config/routes.rb`, so this
same-file check will rarely find a real throttle in practice. Every Rails
finding is marked `"confidence": "low"`.

## Data model

`Route` (in `rules.go`) is the unit every framework scanner produces: file,
line, framework, method (where applicable), path, handler/view name (where
extracted), matched `Category`, whether a same-file rate-limit construct was
found, and a `Confidence` (`high` for Express/Flask, `low` for Django/Rails).
`CheckRoutes` turns every `Route` with `RateLimited == false` into exactly
one `Finding` — `RL001` for `Category.HighRisk()` categories, `RL002`
otherwise — sorted by file then line then code for deterministic output.

## Known scope boundary (all frameworks)

- Rate limiting applied entirely outside the scanned source — an API
  gateway rule, a reverse-proxy `limit_req`, a WAF policy, a completely
  separate microservice sitting in front of the route — is invisible to
  ratelimitgap by design. It only ever sees what's in the file it's reading.
- A route registered dynamically (built from a loop over a config array, a
  framework plugin that auto-generates routes, a path assembled from
  multiple string fragments) will not be recognized at all, since only
  literal string paths are matched.
- Multi-line statements are captured heuristically (`captureStatement` in
  `scan.go` tracks parenthesis depth, not full JS/TS syntax) — a limiter
  reference several statements later in a very unusually formatted file
  could be missed.

These trade-offs are the deliberate, honest v0.1 scope: fast, offline,
zero-dependency pattern matching across four popular web frameworks, not a
semantic, cross-file, or infrastructure-aware analyzer. A future version
could add per-framework AST parsing (tree-sitter) and a config-file
cross-reference mode for Django/Rails to close the two lower-confidence
gaps without changing the CLI's input/output contract.
