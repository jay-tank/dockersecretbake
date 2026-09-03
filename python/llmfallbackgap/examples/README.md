# Examples

- `bare_no_fallback.py` -- **LF001**. A single OpenAI call with no
  try/except and no Router fallback at all.
- `clean_cross_provider_fallback.py` -- **clean**. The except block calls
  a genuinely different provider (Anthropic) with a different client
  variable and a different model.
- `clean_litellm_router.py` -- **clean**. A litellm `Router` constructed
  with `fallbacks=[...]`; every call through that router variable is
  treated as safely routed.
- `lf002_same_provider_retry.py` -- **LF002**. try/except is present, but
  the except block just logs and retries the *same* call/model -- not a
  cross-provider fallback.

Run against all of them:

```bash
llmfallbackgap examples/
```
