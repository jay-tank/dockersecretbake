package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one alerting rule flagged for missing (or effectively zero)
// `for:` duration.
type Finding struct {
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	Message   string   `json:"message"`
	AlertName string   `json:"alert_name"`
	Group     string   `json:"group"`
	File      string   `json:"file"`
}

// severityKeywords is the pragmatic, documented heuristic for "this alert
// wakes someone up right now" used to distinguish AD001 from AD002. It is
// intentionally small and text-based, not a semantic understanding of
// paging policy — see DETAILS.md.
var severityKeywords = []string{"critical", "page", "paging", "urgent"}

// looksHighSeverity applies the AD001 heuristic to one alerting rule: a
// `severity` label of critical/page(ing), or annotation text (summary or
// description) mentioning one of the paging keywords.
func looksHighSeverity(r AlertRule) bool {
	if sev, ok := r.Labels["severity"]; ok {
		low := strings.ToLower(sev)
		if low == "critical" || low == "page" || low == "paging" {
			return true
		}
	}

	text := strings.ToLower(r.Annotations["summary"] + " " + r.Annotations["description"])
	for _, kw := range severityKeywords {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
}

// CheckRules evaluates every alerting rule found across all parsed files and
// returns every Finding for a missing or zero `for:` duration, sorted for
// deterministic output. Recording rules are never passed in here — the
// caller filters them out at parse time.
func CheckRules(files []RuleFile) []Finding {
	var findings []Finding

	for _, f := range files {
		for _, group := range f.Groups {
			for _, rule := range group.Rules {
				if rule.Record != "" {
					// Recording rule: `for:` does not apply, always skip.
					continue
				}
				if rule.Alert == "" {
					// Neither `alert:` nor `record:` — not a rule we recognize.
					continue
				}

				dur, hasFor, err := rule.forDuration()
				if err == nil && hasFor && dur > 0 {
					// Has a real, non-zero for: duration — clean.
					continue
				}

				high := looksHighSeverity(rule)
				code := "AD002"
				sev := Warning
				if high {
					code = "AD001"
					sev = Blocker
				}

				findings = append(findings, Finding{
					Code:      code,
					Severity:  sev,
					AlertName: rule.Alert,
					Group:     group.Name,
					File:      f.Path,
					Message:   findingMessage(code, rule, err, hasFor),
				})
			}
		}
	}

	sortFindings(findings)
	return findings
}

func findingMessage(code string, rule AlertRule, forErr error, hasFor bool) string {
	var reason string
	switch {
	case forErr != nil:
		reason = fmt.Sprintf("has an invalid `for:` value (%s)", forErr)
	case !hasFor:
		reason = "has no `for:` duration set"
	default:
		reason = "has `for:` set to a zero duration, which fires the same as no `for:` at all"
	}

	if code == "AD001" {
		return fmt.Sprintf(
			"alert %q %s — this alert looks paging/critical (severity label or annotation text), so a single noisy sample can trigger a page",
			rule.Alert, reason,
		)
	}
	return fmt.Sprintf("alert %q %s — a single noisy sample can fire it", rule.Alert, reason)
}

// forDuration parses the rule's `for:` field using Prometheus's duration
// syntax. It returns (duration, hasFor, error). hasFor is false when the
// field was entirely absent from the YAML; error is non-nil when the field
// was present but not a valid Prometheus duration.
func (r AlertRule) forDuration() (int64, bool, error) {
	if r.For == "" {
		return 0, false, nil
	}
	d, err := parsePromDuration(r.For)
	if err != nil {
		return 0, true, err
	}
	return d, true, nil
}

// parsePromDuration parses a Prometheus-style duration string such as "5m",
// "1h30m", "30s", "0s", or "1w2d3h4m5s6ms" into total milliseconds. It
// supports the standard Prometheus units: ms, s, m, h, d, w, y (365 days),
// and compound durations formed by concatenating multiple unit segments in
// descending order, matching Prometheus's own model.ParseDuration behavior.
func parsePromDuration(s string) (int64, error) {
	orig := s
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}

	unitMillis := map[string]int64{
		"ms": 1,
		"s":  1000,
		"m":  60 * 1000,
		"h":  60 * 60 * 1000,
		"d":  24 * 60 * 60 * 1000,
		"w":  7 * 24 * 60 * 60 * 1000,
		"y":  365 * 24 * 60 * 60 * 1000,
	}

	var total int64
	i := 0
	matched := false
	for i < len(s) {
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return 0, fmt.Errorf("invalid duration %q: expected a number", orig)
		}
		numStr := s[start:i]

		unitStart := i
		// Unit is letters only; "ms" is the only two-letter unit, all
		// others are single letters.
		for i < len(s) && (s[i] < '0' || s[i] > '9') {
			i++
		}
		unit := s[unitStart:i]
		if unit == "" {
			return 0, fmt.Errorf("invalid duration %q: missing unit after %q", orig, numStr)
		}

		millisPerUnit, ok := unitMillis[unit]
		if !ok {
			return 0, fmt.Errorf("invalid duration %q: unknown unit %q", orig, unit)
		}

		n, err := strconv.ParseInt(numStr, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid duration %q: %w", orig, err)
		}

		total += n * millisPerUnit
		matched = true
	}

	if !matched {
		return 0, fmt.Errorf("invalid duration %q", orig)
	}
	return total, nil
}
