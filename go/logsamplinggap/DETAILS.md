# DETAILS

## The gap

Structured-logging libraries commonly support "sampling" as a knob to
control log volume and cost: keep every Nth repeated record, or drop a
configured fraction of records, rather than emitting all of them. Examples:

- Uber Zap's `zap.Config.Sampling` (`zap.SamplingConfig{Initial, Thereafter}`)
  and the lower-level `zapcore.NewSamplerWithOptions(...)`.
- A hand-rolled Python `logging.Filter` subclass whose `filter()` method
  probabilistically returns `False` for a fraction of records.
- OpenTelemetry-shaped log processor/exporter configuration exposing a
  `sampler`, `sampling_ratio`, or `sample_rate` knob.

These are almost always configured **uniformly across all log levels**,
because that's the simplest thing to write and the sampling knob itself is
level-agnostic by default. The practical effect: a percentage of your
ERROR/CRITICAL/FATAL records are silently dropped along with the routine
INFO/DEBUG noise. This is exactly backwards from what you want during an
incident — incidents are often precisely when log volume (and therefore
sampling pressure) spikes, so the sampler drops the hardest exactly when
you need every error record it can get.

### Prior art check (2026-09-03)

Searched for an existing dedicated static/CLI tool that flags "sampling
config with no error-level exemption" specifically. Found none. What does
exist:

- Zap's own documentation and FAQ describe *why* sampling exists (to avoid
  drowning I/O in repeated errors) and how to disable it (`cfg.Sampling =
  nil`), but does not ship a linter that checks whether an exemption for
  ERROR+ is present.
- OpenTelemetry and observability-vendor guides (Better Stack, Uptrace,
  OneUptime, "Is It Observable") consistently recommend "sample errors at
  100%, sample everything else aggressively" as **advice** — a best
  practice written in prose, not something enforced by `otelcol` config
  validation, `go vet`, or any general-purpose linter we could find.
- General-purpose static analysis tools (staticcheck, golangci-lint's
  bundled linters, Python's `flake8`/`pylint`/`bandit`) have no rule for
  this pattern — it is domain-specific to logging/observability
  configuration and not a generic code-quality or security concern those
  tools target.

So: real, well-documented, human-written advice; no dedicated tooling
enforcing it. That's the gap `logsamplinggap` fills.

## What v0.1 actually recognizes

This is deliberately **regex/text-based pattern matching**, scanned per
file, not an AST-level or cross-file/cross-package semantic analysis. It
recognizes a handful of concrete, real-world shapes and nothing more
exotic.

### LS001 — Zap (Go), blocker

Trigger (any one, found anywhere in a `.go` file):

- `zap.Config{` ... `Sampling: &zap.SamplingConfig{` (a Zap
  `Config` struct literal setting a non-nil `Sampling` field).
- `zapcore.NewSamplerWithOptions(...)`.

Exemption (any one, found *anywhere in the same file* — this is a
file-scoped textual check, not control-flow analysis):

- A level-gate: `>= zapcore.ErrorLevel` / `== zapcore.FatalLevel` /
  `== zapcore.PanicLevel` / `== zapcore.CriticalLevel` (covers the common
  `zap.LevelEnablerFunc(func(lvl zapcore.Level) bool { return lvl >=
  zapcore.ErrorLevel })` idiom).
- `zapcore.NewTee(...)` combined with the literal string `ErrorLevel`
  appearing anywhere in the file (the common pattern of Tee-ing a sampled
  core with a separate, unsampled, error-level-only core).

If a sampling construct is found and neither exemption indicator is
present anywhere in the file, LS001 fires.

**Known limits:** a level-gate or `NewTee`+`ErrorLevel` combination
anywhere in the file counts as an exemption, even if it's actually unrelated
to the sampling construct (e.g. gating something else entirely) — this can
under-report (false negative) in an unusual file that has both an unrelated
error-level gate and a genuinely unexempted sampler. Conversely, a file
that constructs `zap.SamplingConfig` purely for documentation/example
purposes (not actually used to build a real logger) will still be flagged
— this tool has no notion of "is this literal actually wired up as the
active logger."

### LS002 — Python custom filter, warning

Trigger: a class definition matching `class \w+(...Filter...):` (i.e. a
class whose base-class list contains the substring `Filter`, covering
`logging.Filter` and common re-exports), containing a `def filter(self,
record...)` method whose body contains a probabilistic-drop call:
`random.random(...)`, `random.randint(...)`, or `random.uniform(...)`.

Exemption: a `record.levelno >= logging.ERROR` (or `== logging.CRITICAL` /
`== logging.FATAL`) check appearing **textually before** the probabilistic
call within that method body (line-order within the extracted, indentation-
delimited function body).

If the probabilistic call is found and no such bypass precedes it in the
method body, LS002 fires — including when a bypass exists but appears
*after* the probabilistic drop (too late to help, since the record would
already have been dropped).

**Known limits:** this is a purely textual, single-method check. It does
not evaluate the actual boolean logic (e.g. `if record.levelno < logging
.ERROR and random.random() < 0.9:` on one line reads as "before" but is
correct; a `return` embedded in an unrelated nested branch above the
random call would still count as "before" even if it doesn't dominate the
random call on every path). It does not follow a bypass implemented via a
helper function/decorator, and it does not understand `logging.addFilter`
call sites — it only looks at the filter class body itself. This is exactly
the trade-off of scope: recognizing "is there or isn't there a bypass
nearby" is inherently approximate without a full Python AST/CFG.

### LS002 — Generic OpenTelemetry-shaped config, warning

Trigger: a `sampler`, `sampling_ratio`, or `sample_rate` key (case-
insensitive, `:` or `=` assignment — covers YAML, Go struct-literal-ish,
and Python dict-ish configs) set to a numeric value strictly between 0 and
1.0. (`0` disables sampling entirely — everything is dropped or nothing is
sampled depending on interpretation — and `>= 1.0` means "keep everything",
so neither is flagged.)

Exemption: any of `error`/`critical`/`fatal` immediately followed by
`sampl`/`exempt`/`drop_rate` (or the reverse order) appearing anywhere in
the file — covers keys like `error_sample_rate`, `critical_exempt`,
`sampler_error_override`, etc.

**Known limits:** this is the most heuristic of the three checks. It has
no concept of what the config value's *scale* is (percentages expressed as
`10` rather than `0.1` won't match; this v0.1 only recognizes the `0.0–1.0`
ratio convention, which is what Zap-adjacent and most OTel-shaped configs
use). It also doesn't verify the override key actually applies to the same
sampler/processor block — a same-file coincidental match of
`error_something` elsewhere silences the finding even if unrelated. This
tier is intentionally kept as a **warning**, not a blocker, precisely
because the recognition confidence here is lower than Zap's more
structurally distinct config shape.

## Output & exit codes

- Text (default) or `--json` (an array of `{rule, severity, file, line,
  message}` objects, always valid JSON — `[]` when clean).
- Exit `0`: no LS001, and (without `--strict`) any LS002s are reported but
  don't fail the run.
- Exit `1`: at least one LS001, or (`--strict`) at least one LS002.
- Exit `2`: usage error — missing/non-existent source directory, or no
  recognized (`.go`/`.py`/`.yaml`/`.yml`) source files found under it.

## What this tool is not

It is not a semantic analyzer, does not build an AST, does not track
variables across files or verify a sampling config is actually wired into
a running logger, and does not model probability math to check *how much*
is being dropped. It is a fast, honest, pattern-based first pass for a
real footgun that no dedicated tool currently checks for.
