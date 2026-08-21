# Usage

## CLI

```sh
cronoverlapgap check <manifest.yaml> [--json] [--strict]
```

`<manifest.yaml>` is a single file containing one or more `---`-separated
Kubernetes YAML documents. Generate it from your usual rendering pipeline:

```sh
# Helm
helm template ./chart -f values.yaml > /tmp/rendered.yaml
cronoverlapgap check /tmp/rendered.yaml

# Kustomize
kubectl kustomize overlays/prod > /tmp/rendered.yaml
cronoverlapgap check /tmp/rendered.yaml

# Plain manifests directory
cat k8s/*.yaml > /tmp/rendered.yaml
cronoverlapgap check /tmp/rendered.yaml
```

## Flags

- `--json` — emit findings as an indented JSON array instead of text.
- `--strict` — also fail (exit 1) when only CO002 warnings are present. By
  default CO002 prints but doesn't fail the run, since Allow can be a
  deliberate, informed choice for some jobs.

## Exit codes

| Code | Meaning                                                          |
|------|-------------------------------------------------------------------|
| 0    | No findings, or CO002 warnings only (without `--strict`)          |
| 1    | At least one CO001 blocker, or CO002 present with `--strict`      |
| 2    | Usage error, unreadable file, or invalid YAML                     |

## CI wiring (GitHub Actions)

```yaml
- name: Render manifests
  run: helm template ./chart -f values.yaml > rendered.yaml

- name: Check CronJob concurrency-overlap risk
  run: |
    go install github.com/jay-tank/cronoverlapgap@latest
    cronoverlapgap check rendered.yaml
```

A non-zero exit fails the job on any CO001 blocker. Add `--strict` once your
manifests are clean of CO002 warnings to hold that bar going forward.

## Interpreting findings

- **CO001** — set `concurrencyPolicy: Forbid` (skip the new run if the
  previous one is still going) or `Replace` (kill the old run, start the
  new one) on the CronJob's spec, or, if concurrent runs are genuinely safe
  for this job, set `activeDeadlineSeconds` on the job template so a hung
  run can't run forever — ideally do both.
- **CO002** — decide deliberately: if concurrent runs of this job could
  corrupt shared state, race on a lock, or double-charge/double-send
  something, set `concurrencyPolicy: Forbid` or `Replace`. If concurrent
  runs are genuinely fine (e.g. independent, idempotent, stateless work),
  no change is needed — CO002 is a prompt to confirm that, not a mandate.
- **CO000** — the CronJob's `spec.schedule` couldn't be parsed as either
  standard 5-field cron syntax or a supported `@` descriptor. Fix the
  schedule string; cronoverlapgap can't assess overlap risk without it.

## Known limitations

See [../DETAILS.md](../DETAILS.md) for the full list, including:

- Only standard 5-field cron and the trivial `@hourly`/`@daily`/`@midnight`/
  `@weekly`/`@monthly`/`@yearly`/`@annually` descriptors are supported.
  `@every` is not standard cron and is rejected.
- The minimum-interval calculation simulates two years of fire times; for
  schedules whose true minimum gap exceeds that window (extremely rare
  weekday-plus-specific-date combinations), the reported gap is the smallest
  observed in the window rather than the true multi-year minimum. This never
  produces a false CO001, since such schedules are, by construction, not
  short-interval schedules.
- `activeDeadlineSeconds` is read only from `spec.jobTemplate.spec` (the Job
  level). A `PodSpec`-level `activeDeadlineSeconds` field does not exist in
  the Kubernetes API — the field lives only on `JobSpec` — so there is
  nothing else to check.
- `concurrencyPolicy: Allow` written with different casing, or as a
  non-string YAML node, is treated the same as an invalid/absent value and
  triggers CO001/CO002 as appropriate — cronoverlapgap does not validate
  the CronJob against the Kubernetes API schema, only its own three fields
  of interest.
