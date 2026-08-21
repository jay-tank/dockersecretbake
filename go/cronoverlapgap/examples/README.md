# Examples

```sh
go build -o cronoverlapgap ../..  # from this directory, or use go install
cronoverlapgap check sample-manifests.yaml
```

`sample-manifests.yaml` contains four CronJobs illustrating each finding:

- `nightly-backup` — every 5 minutes, no `concurrencyPolicy`, no
  `activeDeadlineSeconds` → **CO001** (blocker).
- `weekly-cleanup` — once a week, no `concurrencyPolicy` → **CO002**
  (warning).
- `db-migration` — every minute, but `concurrencyPolicy: Forbid` → clean.
- `hourly-metrics-with-deadline` — every 10 minutes, no
  `concurrencyPolicy`, but `activeDeadlineSeconds: 120` bounds a hung run
  → **CO002** (warning), not CO001, since the deadline removes the
  "unbounded hang" risk.
