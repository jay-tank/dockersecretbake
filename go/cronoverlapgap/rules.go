package main

import (
	"fmt"
	"time"
)

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one CronJob concurrency-overlap risk flagged in a manifest.
type Finding struct {
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	Message   string   `json:"message"`
	Namespace string   `json:"namespace"`
	Object    string   `json:"object"`
}

// shortIntervalThreshold is the minimum gap, below which a schedule is
// considered "short interval" for CO001 purposes. 15 minutes is short
// enough that a job which merely runs a bit long (network hiccup, a
// slightly bigger batch, cluster contention) will very plausibly still be
// running when the next scheduled run fires.
const shortIntervalThreshold = 15 * time.Minute

// CheckCronJobs runs cronoverlapgap's v0.1 checks against every CronJob
// found in the manifest and returns every Finding, sorted for deterministic
// output.
func CheckCronJobs(jobs []CronJob) []Finding {
	var findings []Finding
	for _, cj := range jobs {
		findings = append(findings, checkCronJob(cj)...)
	}
	sortFindings(findings)
	return findings
}

func checkCronJob(cj CronJob) []Finding {
	object := fmt.Sprintf("cronjob/%s", cj.Name)

	// concurrencyPolicy: Forbid or Replace is always clean, regardless of
	// schedule or activeDeadlineSeconds.
	if cj.ConcurrencyPolicy == "Forbid" || cj.ConcurrencyPolicy == "Replace" {
		return nil
	}
	// Anything else (absent, "", or explicit "Allow") relies on the
	// documented Kubernetes default of Allow.

	interval, err := MinInterval(cj.Schedule)
	if err != nil {
		// An unparseable schedule is a data problem, not something
		// cronoverlapgap can assess for overlap risk; skip silently
		// rather than guessing. (main.go still surfaces YAML-level parse
		// errors separately; this only covers a malformed schedule string
		// inside an otherwise well-formed CronJob.)
		return []Finding{{
			Code:      "CO000",
			Severity:  Warning,
			Namespace: cj.Namespace,
			Object:    object,
			Message: fmt.Sprintf(
				"cronjob %q has an unparseable schedule %q, so its overlap risk could not be assessed: %v",
				cj.Name, cj.Schedule, err,
			),
		}}
	}

	shortInterval := interval < shortIntervalThreshold
	hasDeadline := cj.ActiveDeadlineSeconds != nil && *cj.ActiveDeadlineSeconds > 0

	if shortInterval && !hasDeadline {
		return []Finding{{
			Code:      "CO001",
			Severity:  Blocker,
			Namespace: cj.Namespace,
			Object:    object,
			Message: fmt.Sprintf(
				"cronjob %q fires every %s (schedule %q) with no concurrencyPolicy (defaults to Allow) and no activeDeadlineSeconds — a single hung or slow run has no time limit and will almost certainly overlap its own next scheduled run",
				cj.Name, interval, cj.Schedule,
			),
		}}
	}

	policyDesc := "no concurrencyPolicy set"
	if cj.ConcurrencyPolicy == "Allow" {
		policyDesc = "concurrencyPolicy explicitly set to Allow"
	}
	return []Finding{{
		Code:      "CO002",
		Severity:  Warning,
		Namespace: cj.Namespace,
		Object:    object,
		Message: fmt.Sprintf(
			"cronjob %q has %s, so concurrent runs are permitted by default — confirm this job is safe to run multiple instances of at once (Allow is rarely the right choice for anything that mutates shared state)",
			cj.Name, policyDesc,
		),
	}}
}
