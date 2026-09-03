# llmfallbackgap

Detects LLM completion/chat calls (OpenAI, Anthropic, litellm, Cohere,
Google GenAI SDK shapes) that have **no fallback to a second, different
provider or model** when the primary call fails. Zero runtime
dependencies, pure `ast`-based static analysis -- it never imports or
executes the scanned code.

## Why

A same-provider retry does not protect you from the failure mode that
actually takes an LLM integration down in production: a **provider-wide
outage**, a regional degradation, or an account-level rate-limit event.
When that happens, every request to that provider fails -- retrying the
same provider just retries into the same failure. The fix that actually
survives an incident is falling back to a **different** provider or
model:

```python
try:
    return openai_client.chat.completions.create(model="gpt-4o-mini", messages=msgs)
except Exception:
    return anthropic_client.messages.create(model="claude-3-5-sonnet-latest", messages=msgs)
```

...or routing through a library-level multi-provider router such as
litellm's own `Router` with `fallbacks=[...]` configured. Nothing checks
for the *absence* of this today -- retry/backoff linters (this
workspace's own [`retryless`](https://github.com/jay-tank/retryless))
only check whether the same call is protected against a transient blip,
which is a different, narrower concern. See [DETAILS.md](DETAILS.md) for
the full, verified comparison.

## Install

```bash
pip install llmfallbackgap
```

## Usage

```bash
llmfallbackgap src/                 # scan a directory recursively
llmfallbackgap mymodule.py          # scan a single file
llmfallbackgap src/ --json          # machine-readable output for CI
llmfallbackgap src/ --strict        # also fail on LF002 (warning) findings
```

Exit codes: `0` clean, `1` an LF001 blocker is present (or any finding
under `--strict`), `2` usage/syntax error.

## What it checks (v0.1)

| Rule | Severity | Meaning |
| --- | --- | --- |
| `LF001` | blocker | An LLM call has **no try/except at all** around it, and is not routed through a litellm `Router` with `fallbacks=` configured. A primary-provider failure propagates unhandled, with zero resilience. |
| `LF002` | warning | The call **is** wrapped in try/except, but the except handler does not contain a detectably different provider/model call -- it looks like same-provider retry or log-and-raise, not cross-provider fallback. |

A litellm `Router(..., fallbacks=[...])` construction is recognised as a
safe, library-level fallback mechanism for every call routed through
that router variable -- llmfallbackgap flags the *absence* of a fallback
mechanism, it does not prescribe one specific library.

Suppress a line with a trailing `# llmfallbackgap: ignore` (or
`# noqa: LF001`).

## Library usage

```python
from llmfallbackgap import scan_file

findings = scan_file("mymodule.py")
for f in findings:
    print(f)
```

See [docs/USAGE.md](docs/USAGE.md) for more, and [DETAILS.md](DETAILS.md)
for design rationale, detection scope, and honest limitations.

## License

MIT
