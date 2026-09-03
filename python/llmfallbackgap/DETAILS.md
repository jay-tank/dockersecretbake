# Design notes

## The gap

An LLM integration that calls a single provider with no fallback is
exposed to a class of failure that is common in practice and is *not*
about a transient blip: a **provider-wide outage or regional
degradation** (the whole provider is down, not just one request), an
**account-level rate-limit event** (a burst of traffic trips a shared
quota and every subsequent request 429s until the window resets), or a
**model deprecation/removal** that breaks every call using that model
name at once. In every one of these cases, retrying the *same* call
against the *same* provider retries into the *same* failure -- the
retry adds latency and cost without adding resilience. The pattern that
actually survives these incidents is falling back to a **different**
provider or model: a try/except around the primary call that calls a
different client/provider/model in the except block, or a
library-level multi-provider router (litellm's `Router` with
`fallbacks=[...]`) that handles the failover internally.

## Verified differentiation from `retryless`

This workspace already has [`retryless`](../../../utility/github/retryless)
(a reference-only GitHub utility, not published as a package), which
gates LLM calls on **retry/backoff evidence**. Its scanner
(`utility/github/retryless/scanner.py`) was read directly to confirm its
actual scope before building this tool, rather than assuming it:

- retryless's evidence set is: `max_retries=`/`num_retries=` (>0) on the
  call or the client construction, a `retry`/`backoff`-named decorator on
  an enclosing function, a `try`/`except` **inside a loop** with a
  `*.sleep(...)` call (a hand-rolled backoff loop), or a known SDK
  auto-retry default (modern OpenAI/Anthropic clients retry
  automatically unless `--no-sdk-defaults` is passed).
- None of that evidence involves a **second call site**, a second
  provider, or a second model at all. retryless's `_inspect_call` never
  looks inside an `except` handler's body for another LLM call -- it only
  asks "is *this exact call* protected against being re-issued
  automatically after a transient failure". A file that retries the same
  OpenAI call five times with exponential backoff is fully clean under
  retryless, and would still go down completely during an OpenAI-wide
  outage, because there is no other provider anywhere in the fallback
  path.
- Conversely, llmfallbackgap's LF002 explicitly treats "wrapped in
  try/except, but the except block only retries the *same* call or just
  logs and re-raises" as a **warning** (not clean) -- retryless would
  likely treat that same retry loop as fully protected. The two tools
  disagree on purpose: retryless asks "does a transient blip crash this
  call", llmfallbackgap asks "does a provider-wide failure crash this
  call". Both questions are real, and pairing the two tools gives full
  call-site hygiene the same way retryless already pairs with `waitcap`
  (timeout) and `callstorm` (loop-cost) in this workspace.

No dedicated static CLI doing exactly this (flagging the *absence* of a
cross-provider/cross-model fallback at an LLM call site, distinct from
retry/backoff presence) was found. litellm's own `Router` class is a
real, correct way to *satisfy* this check when configured with
`fallbacks=`, and llmfallbackgap recognises it as such -- the tool's job
is to flag codebases that have **no** such mechanism at all, not to push
one specific library.

## Scope boundaries (v0.1) -- honest, single-file/single-hop

- **Single-file analysis.** Each file is scanned independently; a
  fallback call defined in a different module and invoked through a
  helper function is invisible to this heuristic. This is the single
  biggest documented limitation of LF002 in particular: `except:
  return fallback_completion(text)` where `fallback_completion` is
  defined elsewhere and genuinely calls a different provider is **not**
  detectable here, and will be flagged as LF002. Teams with that pattern
  should suppress with `# llmfallbackgap: ignore` at the call site, or
  keep the fallback call inline/visible in the same function.
- **"Different" is judged by two signals only:** a different
  attribute-chain root variable (`openai_client` vs `anthropic_client`),
  or a different literal `model=`/`engine=` string constant on the same
  variable. A fallback expressed through a dynamic/computed model name
  (an f-string, a variable) is not recognised as different and will be
  flagged, even if it is genuinely a different model at runtime.
- **The `try`/`except` must directly wrap the call** -- the call must be
  in the `body` of a `Try` node (not its `handlers`, `orelse`, or
  `finalbody`); a `finally` block sibling to an unrelated call does not
  count as covering that call.
- **litellm `Router` detection is construction-based only:** it looks
  for a `Router(...)` call assigned to a variable, with a `fallbacks=`
  keyword present at construction time. A `Router` configured with
  `fallbacks` set later via attribute assignment, or constructed inside
  a factory function and returned, is not tracked.
- **Attribution matches known SDK shapes only**, gated by an anchoring
  keyword (`messages=`/`message=`/`prompt=`/`input=`/`contents=`/
  `model=`) -- covers OpenAI (`.chat.completions.create`,
  `.responses.create`, legacy `.ChatCompletion.create`/`.Completion.create`),
  Anthropic (`.messages.create`/`.messages.stream`), litellm
  (`.completion`/`.acompletion`, module-level and via `litellm.`),
  Cohere (`.chat`/`.generate`), and Google GenAI (`.generate_content`).
  An exotic wrapper or a home-grown HTTP client (raw `requests`/`httpx`
  to a provider's REST API) is not detected. It never executes your code.
- No embedding-call coverage in v0.1 -- embeddings rarely have the same
  "user-facing incident" stakes as chat/completion calls, and adding them
  would double the surface area for v0.1's first release; a future
  version may add an `LF00x` for embedding fallback if there's real
  demand.
- No streaming-response partial-fallback semantics (e.g. falling back
  mid-stream after the first chunk) -- only call-site presence of a
  fallback mechanism is checked, not runtime behaviour.

## Non-goals

- Not a retry/backoff checker -- see `retryless` for that; the two are
  complementary, not redundant.
- Not a timeout checker -- see `waitcap`.
- Not a cost/rate-limit-loop checker -- see `callstorm`.
- Not a prescriptive router -- llmfallbackgap does not require litellm or
  any specific library; a plain try/except calling a second, different
  client satisfies the check just as well as a `Router`.
