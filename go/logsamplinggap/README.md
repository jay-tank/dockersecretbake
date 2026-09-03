# logsamplinggap

A static analyzer that flags log-sampling configuration with no explicit
always-keep rule for ERROR/CRITICAL/FATAL-level records.

Log sampling (keeping only a fraction of log records to control volume and
cost — Zap's `SamplingConfig`, a custom Python logging filter that drops
records probabilistically, an OpenTelemetry log processor's `sample_rate`)
is often applied uniformly across all levels for simplicity. That means a
fraction of your actual ERROR-level logs get silently dropped too — exactly
the logs you most need during an incident, when a spike in log volume
(often itself *caused* by the incident) makes the sampler drop the hardest
at the worst possible moment.

Several logging libraries' own docs recommend never sampling errors. That
advice is not enforced by any tooling — `logsamplinggap` checks for it.

## What it finds

| Rule  | Severity | Detects |
| ----- | -------- | ------- |
| LS001 | blocker  | A Go/Zap `zap.Config{...}` (or `zapcore.NewSamplerWithOptions(...)`) sampling construct with no level-gate (`>= zapcore.ErrorLevel`) or Tee'd unsampled error core detected in the same file. |
| LS002 | warning  | A Python custom `logging.Filter` that probabilistically drops records (`random.random()`/`randint`/`uniform`) with no `record.levelno >= logging.ERROR` bypass before the probabilistic check; or a generic OpenTelemetry-shaped log processor config (`sampler`/`sampling_ratio`/`sample_rate` < 1.0) with no error-level override visible in the file. |

LS002 is a warning, not a blocker, because Python/OpenTelemetry recognition
is more heuristic than Zap's more structurally distinct config shape — see
[DETAILS.md](DETAILS.md) for the honest accounting of what this tool can
and cannot see.

## Install

```bash
go install github.com/jay-tank/logsamplinggap@latest
```

Or build from source:

```bash
git clone https://github.com/jay-tank/logsamplinggap
cd logsamplinggap
CGO_ENABLED=0 go build -o logsamplinggap .
```

## Usage

```bash
logsamplinggap scan <source-dir> [--json] [--strict]
```

- Exit `0` — clean (or only warnings, without `--strict`).
- Exit `1` — an LS001 blocker was found, or (with `--strict`) any LS002
  warning was found.
- Exit `2` — usage error (directory not found, or no `.go`/`.py`/`.yaml`/
  `.yml` source files found under it).

See [docs/USAGE.md](docs/USAGE.md) for full flag documentation and worked
examples, and [examples/](examples/) for the fixtures referenced there.

## Scope (v0.1)

This is regex/text-based pattern matching over a handful of concrete,
well-known configuration shapes — not a semantic or AST-level analysis. See
[DETAILS.md](DETAILS.md) for exactly what is and isn't recognized, and the
honest false-positive/false-negative limits of that approach.

## License

MIT — see [LICENSE](LICENSE).
