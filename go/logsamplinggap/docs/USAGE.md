# Usage

```bash
logsamplinggap scan <source-dir> [--json] [--strict]
```

## Flags

- `--json` — emit findings as a JSON array instead of human-readable text.
  Always valid JSON, even when clean (`[]`).
- `--strict` — also fail (exit `1`) when only LS002 warnings are present.
  Without it, LS002-only runs exit `0`.

## Exit codes

| Code | Meaning |
| ---- | ------- |
| 0    | Clean, or only LS002 warnings without `--strict`. |
| 1    | At least one LS001 blocker, or (with `--strict`) any LS002. |
| 2    | Usage error: directory missing/not a directory, or no `.go`/`.py`/`.yaml`/`.yml` files found under it. |

## Examples

The [`examples/`](../examples) directory has worked fixtures for every
finding this tool produces.

### LS001 — Zap sampling config with no error-level exemption

`examples/src/zap_sampling_no_exemption.go`:

```go
cfg := zap.Config{
	Level:    zap.NewAtomicLevelAt(zap.InfoLevel),
	Encoding: "json",
	Sampling: &zap.SamplingConfig{
		Initial:    100,
		Thereafter: 100,
	},
}
```

```console
$ logsamplinggap scan examples/src
[BLOCKER] LS001 zap_sampling_no_exemption.go:13
  Zap sampling configuration found with no detected error-level exemption
  (no level-gate or Tee'd unsampled error core in this file); a fraction
  of ERROR/FATAL logs will be silently dropped.
...
$ echo $?
1
```

### Clean — Zap sampling with a Tee'd unsampled error core

`examples/src/zap_sampling_with_tee_exemption.go` builds a sampled core for
normal traffic and Tees it with a separate, unsampled core gated on
`lvl >= zapcore.ErrorLevel`. No finding.

### LS002 — Python filter with no bypass before the probabilistic check

`examples/src/python_sampling_filter_no_bypass.py`:

```python
class SamplingFilter(logging.Filter):
    def filter(self, record):
        if random.random() < 0.9:
            return False
        return True
```

```console
$ logsamplinggap scan examples/src
[WARNING] LS002 python_sampling_filter_no_bypass.py:9
  Custom logging.Filter uses probabilistic sampling with no detected early
  bypass for record.levelno >= logging.ERROR before the random check;
  ERROR/CRITICAL records may be dropped.
...
$ echo $?
0
$ logsamplinggap scan examples/src --strict
$ echo $?
1
```

### Clean — Python filter that bypasses ERROR level first

`examples/src/python_sampling_filter_with_bypass.py` checks
`record.levelno >= logging.ERROR` and returns `True` *before* the
`random.random()` call. No finding.

### LS002 — OpenTelemetry-shaped config with a low sample rate

`examples/otel_sampling_config.yaml`:

```yaml
processors:
  logs:
    sample_rate: 0.1
```

```console
$ logsamplinggap scan examples
[WARNING] LS002 otel_sampling_config.yaml:3
  OpenTelemetry-shaped log sampling config found (ratio below 1.0) with no
  detected error-level override in this file; ERROR/CRITICAL records may
  be sampled out.
```

Add an `error_sample_rate: 1.0` (or similarly-named) key in the same file
and the finding goes away.

## JSON output

`scan` takes a directory, not a single file. To get just the LS001 finding
in isolation, point it at a directory containing only that fixture (as the
test suite does with `testdata/src/zap_bad`); scanning the full
`examples/src` directory returns every finding in that tree:

```console
$ logsamplinggap scan examples/src --json
[
  {
    "rule": "LS002",
    "severity": "warning",
    "file": "python_sampling_filter_no_bypass.py",
    "line": 9,
    "message": "Custom logging.Filter uses probabilistic sampling with no detected early bypass for record.levelno >= logging.ERROR before the random check; ERROR/CRITICAL records may be dropped."
  },
  {
    "rule": "LS001",
    "severity": "blocker",
    "file": "zap_sampling_no_exemption.go",
    "line": 13,
    "message": "Zap sampling configuration found with no detected error-level exemption (no level-gate or Tee'd unsampled error core in this file); a fraction of ERROR/FATAL logs will be silently dropped."
  }
]
```
