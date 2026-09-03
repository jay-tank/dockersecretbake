# Usage

## CLI

```sh
alertdurationgap check <rules-file.yml|rules-dir> [--json] [--strict]
```

`<rules-file.yml|rules-dir>` is either a single Prometheus alerting-rule
YAML file, or a directory walked recursively for `.yml`/`.yaml` files.

- `--json` prints findings as an indented JSON array instead of text.
- `--strict` makes AD002 (warning) findings also fail the build (exit 1),
  not just AD001.

## Exit codes

| Code | Meaning                                                              |
|------|-------------------------------------------------------------------------|
| 0    | No findings, or AD002 warnings only (without `--strict`)                 |
| 1    | At least one AD001 finding, or `--strict` and any AD002 present           |
| 2    | Usage error, missing/unreadable path, invalid YAML, or no `groups:` key    |

A file (or directory) containing only recording rules, or zero rules at
all, is treated as a clean 0-finding result — not an error. An error is
reserved for cases where the input itself is unusable: a missing path,
YAML that fails to parse, or a file with no top-level `groups:` key at all.

## CI wiring (GitHub Actions)

```yaml
- name: Check alerting rule durations
  run: |
    go install github.com/jay-tank/alertdurationgap@latest
    alertdurationgap check ./prometheus/rules
```

Add `--strict` once your rule set is clean to also gate on AD002 warnings.
Keep `--json` output as a build artifact if you want to track warnings over
time without gating merges on them yet.

## Interpreting findings

- **AD001** — this alert looks like it pages someone (a `severity:
  critical`/`severity: page` label, or paging-flavored annotation text) and
  has no working `for:` duration. Add a `for:` clause sized to the metric's
  noise characteristics (commonly `2m`–`5m` for scrape-level flakiness;
  tune per alert). Treat this as a blocker before shipping the rule.
- **AD002** — a lower-stakes alert with the same gap. Still worth adding a
  `for:` duration, but not gated on by default; use `--strict` to gate on
  it once you're ready.

## Try it against the bundled example

```sh
git clone https://github.com/jay-tank/alertdurationgap
cd alertdurationgap
go run . check examples/rules.yml --json
```

`examples/rules.yml` mixes recording rules with alerting rules — one
paging-flavored alert with no `for:` (AD001), one low-priority alert with
no `for:` (AD002), and one paging-flavored alert with `for: 0s` (also
AD001) — and confirms the recording rules are silently skipped.

## Known limitation: severity heuristic

AD001 vs. AD002 is decided by a small, honest, text-based heuristic (a
`severity` label value, or annotation text containing "page"/"critical"/
"urgent") — not a semantic understanding of your paging policy. A critical
alert whose rule author used different wording (e.g. `severity: sev1`, or
an annotation that says "escalate" instead of "page") will be classified
as AD002 instead of AD001. See [DETAILS.md](DETAILS.md) for the exact list
of matched keywords and label values.
