# Details

## The gap this fills

Searched (August 2026) for existing dedicated tools that scan LLM
fine-tuning dataset *files* (JSONL/CSV in the common training-example
shapes) for PII/secrets, specifically aware of the fine-tuning file
format, before a fine-tuning job runs.

What exists:

- **`pi-secrets-guard`** (GitHub, vaibhav-patel) -- a general-purpose
  secrets/PII scanner for files, diffs, and AI coding agent contexts
  (regex + entropy scanning, Luhn-validated credit cards, SSNs, emails,
  provider API key prefixes). It is a strong, broadly-applicable secrets
  scanner, but it treats input as generic file/diff content -- it is not
  aware of the OpenAI-style `{"messages": [...]}` fine-tuning JSONL shape
  or CSV training-column conventions, so it scans raw file text/lines
  rather than extracting and scanning only the actual training-example
  *content* fields.
- **OpenAI's own tooling** (`openai tools fine_tunes.prepare_data`, and
  current dataset validation in the fine-tuning API/dashboard) validates
  *structural* correctness of the JSONL (well-formed messages, role
  ordering, token counts) -- it does not scan for PII or secrets at all.
- General DLP/PII-scanning products exist for documents, logs, and cloud
  storage, but none found are shaped around "here is a fine-tuning
  training file, extract only the content fields, tell me before I
  submit this to a training job."

`finetuneleak` fills that specific gap: format-aware extraction (JSONL
`messages[].content`, or a named CSV text column) feeding the same class
of regex/Luhn/entropy detectors used by general secrets scanners, but
purpose-built for the pre-fine-tuning-submission checkpoint.

## Honest distinction from `bareprompt` (a related, sibling idea)

`bareprompt` (documented elsewhere in this workspace, not yet built) is a
static-analysis / AST-based check of live prompt-construction call sites
in application code -- it looks at *how a prompt string gets built* in
your source, to catch a runtime prompt that might carry PII into a single
API call or log line at request time.

`finetuneleak` is a completely different artifact and mechanism:

| | bareprompt | finetuneleak |
|---|---|---|
| What it scans | Application source code (AST) | A static training-data file (JSONL/CSV) |
| Mechanism | Code parsing, call-site analysis | Text-content extraction + regex/Luhn/entropy detectors |
| When it runs | At code-review / CI time, on your codebase | Before submitting a dataset to a fine-tuning job |
| Risk caught | A single runtime prompt/log event might carry PII | PII/secrets get permanently baked into model weights |
| Remediation cost if missed | Rotate the secret, redact the log | Can require a full model retrain; verbatim memorization research shows fine-tuned models can regurgitate exact training examples |

They are complementary, not overlapping: bareprompt is about *how you
construct prompts in code*; finetuneleak is about *what is sitting in a
data file about to be trained into weights*. No AST parsing happens in
finetuneleak at all -- it is pure data-file content scanning.

## Detection design

### Why regex/heuristic, not NER/ML

A full NER-based or ML-based PII detector (e.g. a transformer sequence
model) would substantially improve recall on unstructured natural-language
PII mentions, but:

- it pulls in a heavy dependency (a model runtime, model weights, likely
  a GPU-friendly inference stack) for a CLI meant to run in CI on every
  dataset before a fine-tuning submission,
- it turns a fast, deterministic, offline check into something with model
  download/version/licensing considerations,
- regex + checksum + entropy heuristics, while lower recall on prose-style
  PII mentions, are deterministic, auditable, and zero-dependency (stdlib
  only), which matters for a security-adjacent CLI that should be easy to
  vendor, review, and trust.

This is a deliberate v0.1 scoping choice, not an oversight. A future
version could offer an optional heavier NER backend behind an extra
(`pip install finetuneleak[ner]`) without changing the default zero-dependency
install.

### Per-detector notes

**SSN (FL002, warning).** Matches the hyphenated `###-##-####` shape and
also any bare 9-digit run. The bare-digit variant is intentionally
overzealous -- it will match invoice numbers, phone extensions, and other
unrelated 9-digit values. This is a well-known limitation of naive SSN
regexes. Because of this, SSN matches are classified as FL002 (warning,
not blocker) by default, and many legitimate training examples might
discuss "an SSN" as a concept or use an obviously fictional value -- a
human should look, not have the pipeline hard-fail automatically. Use
`--strict` to promote this to a failing exit code once you've reviewed
your corpus.

**Credit card (FL001, blocker).** Candidate 13-19 digit runs (allowing
space/hyphen grouping) are validated with a **Luhn checksum** before being
reported. This is a standard, well-documented technique for cutting false
positives on random long digit sequences: the overwhelming majority of
random 16-digit numbers fail Luhn, so a Luhn-valid match is meaningfully
higher-confidence than a bare digit-count match. It is still a *shape*
check, not a real-card verification (e.g. an issuer/BIN lookup) -- a
Luhn-valid number could still be a synthetic test value (as used
deliberately in this package's own fixtures with the industry-standard
public test number `4111111111111111`), so it is a strong but not perfect
signal, and treated as blocker-severity for that reason.

**API keys (FL001, blocker).** Recognizable provider prefixes (`sk-`,
`sk-proj-`, `AKIA`, `ghp_`, `github_pat_`, `xox[bp]-`) are matched
directly -- these are effectively unambiguous once the prefix and length
match, so they are high confidence. A generic high-entropy long
alphanumeric-string heuristic (mixed character classes, length >= 24,
Shannon entropy >= 3.5 bits/char) catches unlabeled secrets that don't
match a known provider prefix, at lower confidence (classified FL002) --
it will have false positives on things like UUIDs, hashes, or encoded
identifiers that happen to look secret-shaped but are not. This is a
known, accepted trade-off of entropy-based catch-alls, documented rather
than hidden.

**Email (FL002, warning).** Standard email regex. Will match anything
email-shaped including intentionally fictional example addresses (e.g.
`user@example.com`) -- another reason this stays a warning, not a
blocker, by default.

## Redaction policy

None of the above matters if the scanner itself leaks the found value
into its own output. `finetuneleak` never prints a full matched value:
findings are reduced to `<kind redacted, ends 'XXXX'>` (pattern type plus
up to the last 4 non-separator characters) in both human-readable and
`--json` output, and this is asserted directly in
`tests/test_integration.py` by running the real CLI against fixtures that
contain the exact test secret values and checking those exact values
never appear in stdout/stderr.

## Known false-positive / false-negative limits (summary)

- SSN detector matches many non-SSN 9-digit numbers (false positives) --
  hence warning severity, not blocker.
- High-entropy catch-all will flag some non-secret identifiers
  (UUIDs, hashes) -- hence warning severity.
- Prose-style PII embedded in natural language without a recognizable
  shape (e.g. "my name is Alex and I live at 12 Main Street") is **not**
  detected -- this tool targets shape-recognizable PII/secrets (SSNs,
  cards, keys, emails), not general named-entity PII. A dedicated NER
  model would be needed for that, and is explicitly out of scope for v0.1
  (see above).
- Luhn validation eliminates most, not all, false-positive credit-card
  shapes; a Luhn-valid non-card number (rare but possible) would still be
  reported.
