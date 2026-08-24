# Design notes

## The gap, honestly stated

[Drain3](https://github.com/logpai/Drain3) is the most common open-source
building block used inside AIOps log-anomaly-detection pipelines. It is a
**runtime, streaming template-mining library**: you feed it a live stream
of log lines and it incrementally builds/updates a tree of templates
(clusters), optionally persisting that state to a file, Kafka, or Redis so
it survives restarts. Its job is entirely at *log-ingestion* time.

It is **not** a static source-code tool, and it does not compare source
code against anything. Nothing in the Drain3 project (or, as far as could
be found via search, any other dedicated open-source project) statically
cross-references **the log statements written in your source code**
against **an exported template store** to catch the moment a developer's
code change silently invalidates what the store currently recognizes.
That is the specific, narrow gap `logtemplatedrift` fills: a
PR/CI-time static check, not a runtime component, and it never ingests or
processes live log output -- only source code and an already-exported
template store file.

## What "template" means here, and how it differs from Drain3's real algorithm

Drain3's real algorithm is a fixed-depth parse tree keyed by token count
and the first few tokens of a line, with a similarity threshold that
decides whether an incoming line joins an existing cluster or creates a
new one, and clusters are refined online by demoting tokens to wildcards
when enough variation is observed at a position. This is genuinely
sophisticated, and this project does **not** reimplement it.

`logtemplatedrift`'s "template" is a much simpler, purely syntactic
derivation from the **static source of a single log statement**, not from
observed runtime data:

- An f-string's literal text segments are kept as-is; each `{expr}`
  interpolation becomes a `<*>` wildcard (the same wildcard token Drain3
  itself uses in its output, chosen for that reason).
- A `%`-style string (`"... %s ..." % args` or via `%`-operator) has each
  `%s`/`%d`/`%(name)s`/etc. placeholder replaced with `<*>`.
- A `.format(...)` call on a string literal has each `{...}` placeholder
  replaced with `<*>`.
- Adjacent wildcards (e.g. `f"{a}{b}"`, two interpolations with no literal
  text between them) are collapsed into a single `<*>`, matching Drain3's
  practical tendency to treat a contiguous variable span as one masked
  position for comparison purposes.
- Whitespace is collapsed for stable comparison.

**Explicitly simplified / not attempted:**

- No positional/statistical clustering -- each log statement's template is
  derived independently from its own source text, not learned from
  multiple observed lines.
- No masking of "looks like a number/IP/email" *literal* substrings the
  way Drain3's `masking` preprocessing step does (e.g. a hard-coded
  literal IP embedded directly in a message string, with no variable
  interpolation, is treated as literal text here, not masked).
- Only Python `logging`/logger-shaped calls are detected (see below);
  Drain3 is language-and-source-agnostic because it only ever sees the
  rendered text.
- Only the first positional argument to the logging call is treated as the
  message; `logger.info(msg, *args)`-style deferred `%`-formatting where
  `args` are passed as separate call arguments (rather than pre-formatted
  into the string) is not specially unpacked -- if the first argument
  itself contains `%s`-style placeholders as a literal string, those are
  still detected and wildcarded correctly, since detection works on the
  message string's own placeholders regardless of how the values are
  supplied.

## Logging-call detection

A call is treated as a logging call when it has the shape
`<receiver>.<method>(...)` where `<method>` is one of
`debug/info/warning/warn/error/critical/exception/log`, and the receiver's
own name (a bare name like `logger`, or the trailing attribute of a
dotted access like `self.logger`) either is exactly `log`/`logger`/
`logging` or contains the substring `log`. This is a deliberately narrow
*name*-based heuristic, not a real type check -- static analysis without
executing/importing the module cannot resolve `logger`'s real class, and a
name-based heuristic is the same trade-off this workspace's `logredact`
project makes for the identical reason. It means an object named e.g.
`payload_logger` is detected, but one named `reporter` calling `.info()`
is not; this is intentional to avoid false positives on non-logging
`.info()`/`.warning()` calls, which are common on unrelated objects.

## Template store formats

### Plain template list (primary, robustly supported)

A JSON or YAML document that is either a bare array of template strings,
or an object `{"templates": [...]}`. This is the format this project
recommends producing from your own pipeline (e.g. dumping the mined
templates from `template_miner.drain.clusters` as a flat list of
`.get_template()` strings). It has no version-fragility because it is a
format this project defines and fully controls.

### Drain3 native persistence snapshot (best-effort bonus support)

Drain3's real persistence feature serializes its live Python object graph
(the parse tree, `LogCluster` instances, etc.) using `jsonpickle`, via
whichever `PersistenceHandler` you configured (file/Kafka/Redis). That
serialized shape is tied to Drain3's internal class layout and has
changed across Drain3 releases; depending on it exactly would mean either
vendoring `jsonpickle` and pinning to one Drain3 version's object graph, or
silently breaking on the next Drain3 release. Neither is acceptable for a
robust v0.1.

Instead, `load_template_store` does a best-effort recursive walk of the
parsed JSON looking for the well-known cluster fields Drain3 documents in
its own change-event/output objects: a `template_mined` string field, or a
`log_template_tokens` list field (joined with spaces, using the same
`<*>` wildcard token). This correctly recovers templates from Drain3
change-event dumps and from snapshots that preserve those field names, but
it is **not** a guaranteed-complete parser for every historical Drain3
persistence-handler output shape (in particular, older/alternate
`jsonpickle`-tagged object encodings that don't surface those exact key
names will not be found). If `load_template_store` raises because neither
shape was recognized, export a plain template list instead -- that path is
the one this project can make guarantees about.

## The two finding types

- **LT001 (blocker)**: the derived template has zero matches in the store,
  even after allowing for a close-match tolerance. Either genuinely new
  (never captured) or drifted enough to no longer resemble anything
  known.
- **LT002 (warning)**: not an exact match, but the *token-level Levenshtein
  edit distance* between the derived template's tokens and the closest
  stored template's tokens is small relative to length --
  `distance <= max(1, ceil(token_count * 0.34))`. This threshold was
  chosen so that a one- or two-word wording change (e.g. "logged in" ->
  "authenticated") on a normal-length log message flags as LT002 rather
  than LT001, while a template that shares only a couple of tokens with
  the nearest stored template (i.e. is mostly different text) correctly
  falls through to LT001. It is a simple, documented heuristic, not a
  learned or Drain3-equivalent similarity function -- tune it for your
  own log message lengths if you find it too loose or too strict.

### The fixed-literal edge case

A log statement with **no variable interpolation at all** (e.g.
`logger.info("Service starting up")`) produces a template equal to its
own literal text. Such a statement either matches a stored template
**exactly** (if that fixed message was previously captured) or is
reported as **LT001, not LT002** -- there is no "close" version of a fixed
string in this heuristic, because a small edit-distance match against an
unrelated fixed string is far more likely to be a false-positive
coincidence than a genuine drift signal for messages with no variable
content. This is a deliberate choice, not an oversight: leniency here
would blur clearly-new fixed log lines into the lower-severity bucket.

## Scope boundaries (v0.1)

- Python only, via `ast` (no code execution).
- Detects the four common Python string-interpolation styles for the
  message argument: f-strings, `%`-operator, `%` inside the string with
  args passed separately, and `.format(...)`.
- Does not evaluate or trace variables to determine *actual* runtime
  values -- only the literal/interpolation structure of the message
  expression as written.
- No cross-file template deduplication beyond the store lookup itself.

## Non-goals

- Not a log-template mining library (see Drain3 for that).
- Not a runtime anomaly detector.
- Not a general logging-style linter (see `logredact` for PII-in-logs
  concerns in this workspace).
