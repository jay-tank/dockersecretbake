# agentmemorytaintgap — DETAILS

## The gap this fills

Prompt injection is usually discussed as a single-turn problem: untrusted
content (a scraped page, a tool result, a crafted user message) gets built
into one LLM prompt, and the model's *response* to that one call is what's
at risk. That's the shape tools like `echofence` cover.

Agent frameworks with **persistent/long-term memory** introduce a different
failure mode. When an agent explicitly *writes* content into a memory store
— because the framework encourages "remembering" facts, summaries, or past
tool results across sessions — that write becomes a trust boundary crossing
of its own. If the content being written was itself untrusted (attacker- or
externally-controlled), and it gets stored with no marker distinguishing it
from the agent's own reasoning, every *future* prompt that reads that memory
back in treats it as ground truth. The attack surface is not "one bad
response" — it's "every future response until the memory store is purged or
the poisoned entry is found."

This is a real, currently-discussed, and distinct risk category. As of
research current through 2026, multiple papers explicitly separate memory
poisoning from ordinary (single-turn) prompt injection on exactly this
timing/persistence axis:

- *"From Untrusted Input to Trusted Memory: A Systematic Study of Memory
  Poisoning Attacks in LLM Agents"* (arXiv 2606.04329) — memory poisoning
  lets an adversary insert malicious information into an agent's long-term
  memory, which then persistently influences future behavior without
  further attacker involvement, explicitly distinguishing it from
  traditional single-session prompt injection.
- *"A Survey on Long-Term Memory Security in LLM Agents: Attacks, Defenses,
  and Governance Across the Memory Lifecycle"* (arXiv 2604.16548).
- *"Securing LLM-Agent Long-Term Memory Against Poisoning..."*
  (arXiv 2606.24322).
- Industry coverage: OWASP's "Agent Memory Guard" guidance, and vendor posts
  (WorkOS, Medium/independent security writers) describing memory poisoning
  as an attack that "waits" — content stored in one session that steers a
  consequential action weeks later, in a different session.

Existing detection work in this space (e.g. "Ratine", MEMSAD, and similar)
operates at **runtime**, inspecting the actual content sitting in a live
memory store / vector database for injected instructions or anomalies.
Nothing found in that search is a **static, source-code-level AST linter**
that flags the *write call site itself* — i.e. catches the vulnerable
pattern in code review, before the agent ever runs, the same way a SAST tool
catches a SQL-injection-shaped string concatenation before the query ever
executes. That's the gap `agentmemorytaintgap` fills.

## Honest relationship to echofence (verified, not assumed)

Both tools were built in this workspace and both are prompt-injection
adjacent, so the distinction needs to be genuine, not cosmetic. This was
checked against echofence's actual README/DETAILS, not assumed:

- **echofence's scope** (confirmed from its own docs): it flags untrusted
  *external* content (web scrape, retrieved RAG doc, email/file/PDF text,
  tool/MCP output) built directly into an **LLM prompt/message sink**
  (`messages=`, `prompt=`, LangChain message constructors, etc.) with no
  delimiter/isolation. Its own DETAILS.md explicitly scopes it as the
  *indirect* OWASP LLM01 variant — external content reaching a prompt.
  Nothing in echofence's source recognizes memory-store write methods
  (`save_context`, `chat_memory.add_*`, vector-store `.add`/`.upsert`, or
  custom `remember`/`store_memory` helpers) as sinks at all — its sink list
  is specifically LLM call kwargs and chat-message constructors.
- **agentmemorytaintgap's scope**: the sink is a **memory-write call**, not
  a prompt-construction call. The artifact produced by a miss is different
  too — an unflagged echofence gap produces one bad response; an unflagged
  agentmemorytaintgap gap produces a **persisted, replayable** poisoned
  memory entry that resurfaces in every subsequent turn that reads that
  memory back.
- **They do not overlap in code**: echofence never inspects `.save_context`/
  `.chat_memory.*`/vector-store `.add`/`.upsert`/`remember`-shaped calls as
  sinks, and agentmemorytaintgap never inspects `messages=`/`prompt=`
  LLM-call kwargs as sinks. A codebase that calls a tool, feeds the *raw*
  result straight into a prompt (echofence's concern) and *separately*
  saves that same raw result into long-term memory (agentmemorytaintgap's
  concern) needs both tools — fixing one does not fix the other, since the
  fix locations (the prompt-construction call vs. the memory-write call)
  are different lines of code, and a codebase can have either problem
  without the other (e.g. a raw tool result is fenced before hitting the
  prompt, echofence clean, but the *same* raw value is separately persisted
  into memory unsanitized, agentmemorytaintgap flags it — or vice versa: a
  tool result is sanitized before being remembered, but a *different*,
  unrelated external string is dropped unfenced into a prompt elsewhere).
- **Timing/risk-shape distinction (the actual justification for a separate
  tool, not just a separate sink list)**: echofence's risk window is one
  request/response cycle — the poisoned content is gone once that call
  returns. agentmemorytaintgap's risk window is the **lifetime of the
  memory store** — a write that succeeds once can be read back and
  re-injected into arbitrarily many future prompts, across sessions, without
  the attacker doing anything further. This mirrors exactly the distinction
  the 2026 memory-poisoning literature draws between single-session prompt
  injection and memory poisoning.

## Detection method (exact scope, stated honestly)

This is **not** full data-flow / taint tracking. It is a pragmatic,
heuristic, `ast`-only pass, described precisely so the false-positive and
false-negative surface is knowable:

1. **Per-function scope only.** Every `FunctionDef`/`AsyncFunctionDef` in the
   module is analyzed independently. A memory write in one function can
   never be traced to an assignment made in a different function, a class
   `__init__`, or a module-level global — that is out of scope for v0.1.
2. **Memory-write recognition is call-shape + naming based**, listed in full
   in README.md: `save_context`, `chat_memory.add_message`/
   `add_user_message`/`add_ai_message` (LangChain-shaped); `.add`/`.upsert`
   on a variable whose name contains `memory`, `mem_store`, or `long_term`
   (generic vector-store-as-memory — there is no single standard "agent
   memory" API across frameworks the way there is for e.g. HTTP requests,
   so this is a naming heuristic, not a type check); and free-function or
   bound-method calls named `remember`, `store_memory`, or `save_memory`
   (custom memory pattern).
3. **Origin tracing is single-hop, within the writing function.** For the
   value passed to a recognized memory-write call, the analyzer looks at:
   - If it's a direct call expression (e.g. `search_tool.run(query)` used
     inline) — classified immediately by call shape.
   - If it's a bare variable name — the analyzer looks at how that name was
     **last assigned** earlier in the same function (one hop back to that
     assignment's right-hand side, not further). If that assignment's RHS
     is itself another variable reference (not a call), the origin is
     `unknown` rather than chased further — this is the "single-hop" line.
   - If it's a bare function **parameter** with no prior assignment, the
     analyzer checks only its **name** for a user-input signal
     (`user_input`, `user_message`, `raw_input`, `user_query`, `message`) —
     otherwise it's `unknown` (AT002), since a parameter's true origin is a
     caller-scope question this tool does not follow.
   - f-strings are inspected part-by-part; if any embedded expression is
     untrusted, the whole f-string is untrusted; if all embedded parts are
     provably trusted, it's trusted; otherwise unknown.
4. **Untrusted-origin call shapes**: `.run(...)`/`.invoke(...)` on a
   variable named with `tool` in it; a call to a module-level function
   decorated with a recognizable `@tool` decorator (matched by decorator
   name only, not by import source); `requests`/`httpx`/`aiohttp`
   `.get/.post/.put/.patch/.delete(...)`; a call to a function literally
   named `fetch`.
5. **Trusted-origin call shapes** (short-circuit to safe, never flagged):
   `.invoke(...)`/`.generate(...)`/`.predict(...)`/`.run(...)`/`__call__`
   on a variable named with `llm`, `model`, or `chat` in it — the model's
   own output.
6. **Sanitization short-circuit**: if any call in the same function whose
   name contains `sanitize`, `clean`, `validate`, `tag_source`, or
   `mark_untrusted` is applied (as a positional first argument) to a
   variable that also appears in the memory-write argument expression, the
   finding for that write is suppressed entirely — no confidence scoring,
   binary short-circuit, matching the sibling tools' style.
7. Anything that can't be classified as trusted or untrusted by the rules
   above is `unknown`, which becomes **AT002** (warning) rather than a
   confident **AT001** (blocker) — the tool would rather under-claim
   confidence than mislabel an ambiguous case as a hard blocker.

### Known false negatives (by design, v0.1)

- A memory-store variable not containing `memory`/`mem_store`/`long_term`
  in its name (e.g. `db.add(tool_result)`) is invisible — the generic
  vector-store pattern only fires on the naming heuristic.
- A tool call through a wrapper/adapter that doesn't match `.run()`/
  `.invoke()` on a `tool`-named variable, or isn't `@tool`-decorated by a
  name this tool recognizes, is invisible.
- Any origin resolved through more than one assignment hop, through a
  class attribute, through a different function, or through a container
  (list/dict) mutation is `unknown` at best, not a confident AT001.
- A sanitize/tag function that doesn't match the recognized name
  substrings is invisible — the write would be flagged as if unsanitized.

### Known false positives (by design, v0.1)

- A variable genuinely named `memory`/`db_memory`/etc. that isn't actually a
  long-term memory store will still trigger the generic vector-store
  pattern if `.add()`/`.upsert()` is called on it.
- A function named `remember`/`store_memory`/etc. that does something
  unrelated to agent memory (e.g. a cache) will still be treated as a
  memory-write sink.
- A `sanitize`-named function that doesn't actually neutralize untrusted
  content (e.g. it only trims whitespace) still short-circuits the finding
  — the tool trusts the function's name, not its behavior.

## Verification performed for this release

- `pip install -e '.[dev]'` in an isolated editable install of this
  package only.
- `pytest tests/ -v` — all unit and CLI tests passing (see `docs/USAGE.md`
  test-run output).
- Real CLI runs against all four `examples/` fixtures: an AT001 blocker
  (tool output and HTTP fetch stored unsanitized), a clean sanitized
  example, a clean example storing the LLM's own response, and an AT002
  ambiguous-origin example — confirmed each produces the expected exit code
  and finding shape.

## License

MIT © Jay Tank
