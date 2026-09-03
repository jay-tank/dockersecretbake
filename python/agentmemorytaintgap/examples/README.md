# Examples

- `unsafe_tool_output.py` — two AT001 blockers: raw tool/search output and a
  raw HTTP fetch response stored directly into memory with no sanitization.
- `clean_sanitized.py` — the same tool-output-into-memory pattern, but the
  value passes through a `sanitize(...)` call first. No finding.
- `clean_llm_response.py` — the LLM's own generated response (`llm.invoke(...)`)
  stored into memory. Never flagged — this is the expected, safe pattern.
- `ambiguous_origin.py` — an AT002 warning: the stored value is a bare
  function parameter with no naming signal either way.

Run against all of them:

```bash
agentmemorytaintgap examples/
```
