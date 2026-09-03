# alertdurationgap

Find Prometheus/Alertmanager alerting rules with no `for:` duration set —
the classic "one noisy sample pages someone at 3am" footgun.

Without a `for:` clause, Prometheus fires an alert the instant its
expression evaluates true on a single scrape. A brief CPU spike, one failed
health check, or a momentary network blip during a scrape is enough to
trigger a full alert, even though the underlying condition might resolve
itself within seconds. The `for:` duration requires the condition to stay
continuously true for that long before firing — the standard, widely
recommended way to avoid alert fatigue and flapping. It's easy to forget
when writing a new rule, and nothing in Prometheus itself warns you about
it. alertdurationgap statically scans your alerting rule YAML and flags
every rule missing it.

## What it checks (v0.1)

- **AD001** (blocker) — an alerting rule that *looks* paging/critical (a
  `severity: critical`/`severity: page` label, or `summary`/`description`
  annotation text mentioning "page", "critical", or "urgent") has no `for:`
  duration, or `for: 0s`/`for: 0m` (functionally identical to none). This
  is the highest-stakes case: a single noisy sample paging someone at 3am.
- **AD002** (warning) — any other alerting rule with no `for:` duration.
  Still worth a look, lower urgency.

Recording rules (`record:` instead of `alert:`) are always skipped — `for:`
does not apply to them.

## Install

```sh
go install github.com/jay-tank/alertdurationgap@latest
```

## Usage

```sh
alertdurationgap check ./rules
alertdurationgap check rules.yml --json
alertdurationgap check ./rules --strict
```

`check` accepts a single YAML file or a directory (walked recursively for
`.yml`/`.yaml` files). See [docs/USAGE.md](docs/USAGE.md) for CI wiring and
how to read findings.

## Exit codes

| Code | Meaning                                                        |
|------|-----------------------------------------------------------------|
| 0    | No findings, or AD002 warnings only (without `--strict`)         |
| 1    | At least one AD001 finding, or `--strict` and any AD002 present   |
| 2    | Usage error, missing/unreadable path, invalid YAML, or no `groups:` key |

A file (or every file in a directory) containing only recording rules — or
no rules at all — is a clean, zero-finding result, not an error.

## Try it against the bundled example

```sh
git clone https://github.com/jay-tank/alertdurationgap
cd alertdurationgap
go run . check examples/rules.yml
```

## Scope

alertdurationgap parses the standard `groups: [{name, rules: [...]}]`
Prometheus alerting-rule YAML shape and applies a real, correct parser for
Prometheus's duration syntax (`ms`/`s`/`m`/`h`/`d`/`w`/`y`, including
compound durations like `1h30m`). It does not validate PromQL syntax, does
not talk to a running Prometheus/Alertmanager, and does not evaluate
whether a chosen `for:` duration is itself well-tuned — it answers one
narrow question: *does this alert have a `for:` duration at all?* See
[DETAILS.md](DETAILS.md) for the exact severity heuristic, known
limitations, and how this compares to existing tools like `promtool` and
`pint`.

## License

MIT — see [LICENSE](LICENSE).
