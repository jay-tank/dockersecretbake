# Details

## The problem

Kubernetes documents `CronJob.spec.concurrencyPolicy` as defaulting to
`Allow`: if a scheduled run is still executing when the next scheduled run
is due, both run at once. That's fine for stateless, idempotent, or
read-only jobs. It's a real incident for anything that isn't — a nightly
backup that starts taking 25 hours as data grows silently starts running
two-at-a-time; a database migration or lock-holding job racing itself;
a report job double-sending an email. The failure is silent until it
isn't: the schedule and the policy both look "fine" until a run happens to
run long.

## Honest comparison against existing tools

Before building this, I checked whether the well-known general-purpose
Kubernetes manifest linters already cover this.

**They partly do.** kube-linter ships a rule named
`CRONJOB_MISSING_CONCURRENCYPOLICY_KEY`, which fails when a CronJob has no
`concurrencyPolicy` set, or has it set to `Allow`, and recommends `Forbid`
or `Replace`. Datree/CloudGuard's hosted rule catalog has an equivalent,
"Prevent CronJob from executing jobs concurrently"
(`CRONJOB_INCORRECT_CONCURRENCYPOLICY` family). Both are a straightforward,
undifferentiated version of what this tool calls **CO002**: flag any
CronJob relying on the Allow default, with no further reasoning about
whether that default is actually dangerous for that specific job.

I could not find a documented rule in kube-score's rule list, kubeaudit's
auditor list, Polaris's check catalog, or Kubescape's control library that
mentions `concurrencyPolicy` or CronJob overlap at all — those four don't
appear to check this dimension of CronJobs in any form as of this writing.

**What none of them do — and what this tool's real value is** — is CO001:
actually computing each CronJob's schedule's true minimum time between two
consecutive fires (correctly handling steps, ranges, comma-lists,
wraparound ranges, and the POSIX day-of-month/day-of-week OR-rule — not a
regex guess at "looks like a short schedule"), cross-referencing that
against whether `activeDeadlineSeconds` bounds a hung run, and using that
combination to separate "this specific CronJob is in the danger zone" from
"this CronJob merely uses the default, which may well be a deliberate,
safe choice." A blanket "no concurrencyPolicy is bad" rule (what kube-linter
and Datree already do) can't make that distinction — it fires identically
on a job that runs every minute with no deadline and on a job that runs
once a year, even though only the former is actually likely to overlap
itself in practice.

**Where that leaves this tool:**

- If your goal is "flag every CronJob missing an explicit concurrencyPolicy"
  (CO002 alone), kube-linter or Datree already do this, and if you already
  run one of those in CI, you don't need a second single-purpose tool just
  for that.
- The genuinely new capability is CO001: a real cron-interval computation
  correlated with `activeDeadlineSeconds` to separate "objectively dangerous
  right now" from "using a default that might be fine." That distinction
  does not appear to exist in any of the six tools checked.
- The secondary, and legitimate, angle used elsewhere in this author's
  package set (netpolgap, gqlvet-vs-graphlock) also applies here: a
  zero-config, single-purpose static binary that answers one question is a
  much smaller ask for a CI gate than installing and configuring
  kube-linter (which ships ~30 unrelated rules you'd need to tune) just to
  get its one relevant check.

This is reported plainly rather than glossed over: CO002 alone is not
novel. CO001 is the genuine gap-fill, and it's the reason this tool
computes an actual minimum-interval simulation instead of a superficial
"is concurrencyPolicy set" check.

## What v0.1 covers

- `kind: CronJob` with `apiVersion: batch/v1` (the only version served by
  any Kubernetes release currently supported upstream) or the legacy
  `apiVersion: batch/v1beta1` (removed from the Kubernetes API entirely in
  1.25, June 2022, but still checked here since manifests written for
  older clusters, or not yet migrated, are common in the wild).
- `spec.concurrencyPolicy`: absent, `"Allow"` (any other string), `Forbid`,
  or `Replace`. `Forbid`/`Replace` are always clean, regardless of
  schedule.
- `spec.schedule`: standard 5-field cron (`minute hour day-of-month month
  day-of-week`), including:
  - `*` (every value)
  - `*/n` (every nth value)
  - single values (`5`)
  - inclusive ranges (`1-5`)
  - stepped ranges (`1-30/5`)
  - comma-separated lists combining any of the above (`0,15,30,45`)
  - wraparound ranges where the start is numerically greater than the end,
    used for overnight/weekend windows (`22-2` for hours, `5-1` for
    day-of-week)
  - the standard POSIX rule that when both day-of-month and day-of-week are
    restricted (neither is `*`), a day matches if *either* field matches,
    not both
  - the trivial descriptor macros `@yearly`/`@annually`, `@monthly`,
    `@weekly`, `@daily`/`@midnight`, `@hourly` (translated directly to
    their standard 5-field equivalents)
- `spec.jobTemplate.spec.activeDeadlineSeconds`: read as an `int64`;
  absent or `<= 0` is treated as "no deadline."

## What v0.1 does not cover, on purpose

- **`@every <duration>` is not supported.** It's not part of standard cron
  syntax, has no fixed calendar semantics, and the Kubernetes CronJob
  `schedule` field documentation does not describe it as accepted syntax.
  A CronJob using it will produce a CO000 (unparseable schedule) finding.
- **Time zones are ignored.** `spec.timeZone` (stable since Kubernetes
  1.27) does not change a schedule's *minimum interval between fires* — a
  `*/5 * * * *` schedule fires every 5 minutes in any time zone — so it has
  no effect on CO001/CO002 and is not parsed.
- **The minimum-interval simulation runs over a fixed 2-year window**
  (minute-by-minute, starting from a fixed reference Monday), not a
  symbolic/closed-form calculation. This is enough to find the true minimum
  gap for every schedule dangerous enough to matter for CO001 — by
  definition, a schedule that fires more often than every 15 minutes
  produces thousands of fires inside a 2-year window, so the true minimum
  is always found. It is *not* guaranteed to find the true minimum gap for
  a schedule whose minimum happens to be longer than 2 years (an extremely
  unusual specific-weekday-of-a-specific-date combination); such a schedule
  instead reports the smallest gap actually observed in the window. This
  never produces a false CO001, since a schedule with a multi-year minimum
  gap is definitionally not a short-interval schedule.
- **No validation against the Kubernetes API schema.** cronoverlapgap reads
  three fields (`concurrencyPolicy`, `schedule`, `activeDeadlineSeconds`)
  and ignores everything else, including whether the manifest would
  actually be accepted by a real API server (missing required fields,
  invalid container specs, etc.). Use `kubectl apply --dry-run=server` or a
  general-purpose linter alongside this tool for that.
- **No suspend / job-history / backoff-limit analysis.** Those fields don't
  bear on concurrency-overlap risk and are out of scope for this tool's one
  job.
- **15-minute short-interval threshold is a fixed heuristic**, not
  user-configurable in v0.1. It was chosen because a job scheduled more
  often than every 15 minutes leaves very little margin before a
  merely-somewhat-slow run collides with its own next invocation; jobs on
  longer schedules get more benefit of the doubt (CO002 instead of CO001).
