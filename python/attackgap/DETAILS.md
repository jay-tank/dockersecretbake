# Design notes

## Problem

Detection-engineering teams accumulate Sigma rules over years. Two forms
of drift are common and hard to see without tooling:

- **Coverage gaps**: nobody actually knows, at a glance, whether the
  ruleset covers the technique set relevant to a given threat (a
  ransomware family, a specific actor, a compliance requirement). Rule
  counts and dashboards built ad hoc from tags don't answer "what's
  missing" directly.
- **Taxonomy drift**: MITRE ATT&CK periodically deprecates a technique ID
  and folds it into a new, more specific one (e.g. `T1086` PowerShell
  became `T1059.001`). A rule still tagged with the old ID keeps working
  as a detection, but silently stops appearing in any dashboard or
  Navigator layer built against the current taxonomy — so "coverage"
  numbers quietly become wrong over time with no error or warning.

## Why this isn't another static source-code linter

The reference utility catalog has ~25 Go tools that scan application
*source code* for CWE-style anti-patterns (hardcoded secrets, injection
sinks, unsafe deserialization, etc.). `attackgap` does not read or
analyze application source code at all. Its input is:

1. Sigma detection-rule YAML (a declarative rule format for SIEM
   detections), and
2. a target list of MITRE ATT&CK technique IDs.

The mechanism is set comparison against a threat taxonomy, not pattern
matching against code. This is squarely a detection-engineering / SOC
tooling problem, distinct in both input domain and purpose from a
source-code linter.

## Why this isn't a sibling package

- Not `sessionlock` (PHP session source-code scanner — different domain
  entirely: source code, not detection rules).
- Not `rotwatch` in the utility catalog (credential-age tracking) — no
  relation to detection-rule taxonomy coverage.
- No other sibling package (`disputeguard`, `crdshift`,
  `billing-invariant`, `fxguard`, `witdrift`, `queuewatchdog`,
  `scopeward`, `entitlementguard`) touches detection engineering, Sigma,
  or MITRE ATT&CK at all.

## v0.1 scope

Two deterministic, offline checks:

1. `coverage`: set difference between a target technique list and the
   union of technique IDs tagged across a rules directory.
2. `stale`: rules tagged with a technique ID present in a small,
   hand-curated map of deprecated-to-replacement ATT&CK IDs.

Both operate purely on parsed YAML tags — no network calls, no live
MITRE ATT&CK feed. This keeps results deterministic and testable, at the
cost of the deprecated-technique map needing manual updates as MITRE
publishes new deprecations. That tradeoff is explicit and documented
rather than hidden behind a "looks live" API.

Named profiles (`ransomware-core`, `initial-access-core`) are small,
illustrative starting points bundled for convenience — real assessments
should pass a `--target` file tailored to the threat in scope.

## Non-goals for v0.1

- No sub-technique rollup logic (a rule tagged `T1059.001` does not count
  as covering the parent `T1059` or vice versa — they are treated as
  distinct target IDs, matching how Sigma tags are actually written).
- No live MITRE ATT&CK STIX feed integration.
- No YARA support (Sigma only).
