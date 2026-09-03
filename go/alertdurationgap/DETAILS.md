# DETAILS

## The gap

Prometheus alerting rules fire an alert the instant their expression
evaluates true on a single scrape — unless a `for:` duration is set,
requiring the condition to stay continuously true for that long first.
Omitting `for:` (or leaving it functionally zero) is a well-known,
widely-documented reliability footgun: a transient blip (a momentary CPU
spike, one failed scrape, a brief network hiccup) fires the alert and can
page someone for a condition that resolved itself within seconds. Nothing
in Prometheus itself warns you when you forget it.

## Honest prior-art check

- **`promtool check rules`** (Prometheus's own tool) validates YAML
  structure and PromQL expression syntax, and separately flags a small set
  of structural lint issues (e.g. duplicate rules, via `--lint`). It does
  **not** have a check for a missing or zero `for:` duration. Confirmed via
  the Prometheus docs and GitHub issues (e.g.
  [prometheus/prometheus#8613](https://github.com/prometheus/prometheus/issues/8613),
  the tracking issue for adding rule-linting to promtool).
- **[cloudflare/pint](https://github.com/cloudflare/pint)** is a real,
  general-purpose Prometheus rule linter that *does* have a relevant
  check — [`alerts/for`](https://github.com/cloudflare/pint/blob/main/docs/checks/rule/for.md),
  which can enforce a minimum (and/or maximum) `for:`/`keep_firing_for`
  duration. Being honest about this: pint is real prior art for the
  general idea. The differences that make alertdurationgap worth having
  standalone:
  - pint's `for` check is **opt-in and configurable** — you write a pint
    config enabling and tuning it (minimum duration, which rules it
    applies to, etc.) before it does anything. alertdurationgap runs with
    zero configuration: point it at a rules file/directory and it applies
    a fixed, documented rule immediately.
  - alertdurationgap's default behavior is severity-tiered out of the box
    (AD001 blocker for paging-flavored alerts, AD002 warning otherwise) —
    a specific, opinionated triage that pint's generic `for` check does not
    do on its own.
  - alertdurationgap is a single-purpose CLI: install it, run one command,
    get an exit code you can drop straight into CI without adopting a
    much larger general rule-linting toolchain if you only want this one
    check.
  - It does **not** claim to replace pint for teams that already want the
    dozens of other checks pint offers (unused labels, template
    validation, series existence via a live Prometheus, etc.) — for that
    broader job, pint is the more mature, more capable tool.

So: not a completely unclaimed niche (pint's `alerts/for` check is real,
configurable prior art), but a genuinely different, narrower, zero-config
tool solving the same specific problem — this is documented honestly here
rather than claimed as fully novel.

## Severity heuristic (AD001 vs. AD002)

There is no standard, machine-readable way to know "does this alert page a
human" from the YAML alone — that's a property of your Alertmanager routing
config, not the rule file. alertdurationgap uses a pragmatic, textual
heuristic instead of trying to cross-reference routing config:

A rule is classified **AD001** (blocker) if, in addition to having no
working `for:` duration, either:

1. Its `labels.severity` value (case-insensitive) is exactly `critical`,
   `page`, or `paging`; **or**
2. Its `annotations.summary` or `annotations.description` text
   (case-insensitive, substring match) contains any of: `critical`, `page`,
   `paging`, `urgent`.

Every other alerting rule with no working `for:` duration is **AD002**
(warning).

This is intentionally a small, documented, honest heuristic — not a claim
of understanding your actual paging policy. Known false negatives: a
critical alert using different wording entirely (e.g. `severity: sev1`,
`severity: p1`, or annotation text like "escalate immediately" with none of
the matched keywords) will be classified as AD002. Known false positives:
a non-paging alert whose description happens to mention "urgent" in an
unrelated sense (e.g. "no urgent action needed") would be classified as
AD001. Both directions are accepted trade-offs for a zero-config, no-API
static check; teams with a stricter mapping between labels and paging
policy can post-process `--json` output against their own label taxonomy.

## What counts as "no `for:` duration"

- The `for:` key is absent from the rule entirely.
- The `for:` key is present but its value parses to zero duration (`0s`,
  `0m`, `0h`, or any combination summing to zero, e.g. `0m0s`).
- The `for:` key is present but its value fails to parse as a valid
  Prometheus duration at all (e.g. a typo like `5munites`) — treated as
  effectively "no working `for:`" rather than a separate error, and
  reported with a message naming the parse failure. The finding's severity
  (AD001 vs. AD002) is still decided by the same heuristic above.

Anything else — a `for:` value that parses to a duration greater than
zero — is clean and produces no finding.

## Duration parser scope

`parsePromDuration` (in `rules.go`) implements Prometheus's own duration
grammar: one or more `<number><unit>` segments concatenated with no
separator, in descending unit order (matching how Prometheus's
`model.ParseDuration` works and how real rule files are written). Supported
units:

| Unit | Meaning        |
|------|-----------------|
| `ms` | milliseconds    |
| `s`  | seconds         |
| `m`  | minutes         |
| `h`  | hours           |
| `d`  | days (24h)      |
| `w`  | weeks (7d)      |
| `y`  | years (365d)    |

Compound durations are supported (`1h30m`, `1w2d3h4m5s6ms`, etc.). Negative
durations, bare numbers with no unit, and unknown unit suffixes are all
rejected as parse errors. This is a real, from-scratch parser exercised by
unit tests covering every unit, compound combinations, and zero-duration
edge cases — not a naive "is the string non-empty" check.

## Parsing scope

- Only the standard `groups: [{name, rules: [...]}]` shape is understood.
  `rules[]` entries are distinguished as alerting (`alert:` key present) or
  recording (`record:` key present); anything with neither is silently
  ignored.
- A file (or every file under a scanned directory) with `groups:` present
  but containing zero alerting rules — either no rules at all, or
  recording rules only — is a clean, zero-finding result. This is
  deliberate: a rules file with nothing to flag is not a usage error.
- A file with no top-level `groups:` key at all, or YAML that fails to
  parse, is treated as a usage error (exit 2) — such a file is not a valid
  Prometheus rule file at all, as distinct from a valid-but-empty one.
- alertdurationgap does not evaluate PromQL expressions, does not connect
  to a running Prometheus, and does not judge whether a *given* `for:`
  duration is well-chosen (too short/too long for the metric) — only
  whether one exists and is non-zero.
