package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one unsafe-retry-configuration issue flagged at a specific
// call site.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Kind     string   `json:"construct"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
}

// Evaluate applies retrystorm's three rules (RS001/RS002/RS003) to every
// retry construct found in source and returns the resulting findings,
// sorted by file then line for deterministic output.
func Evaluate(constructs []Construct) []Finding {
	var findings []Finding

	for _, c := range constructs {
		if !c.HasBackoff {
			findings = append(findings, Finding{
				Code:     "RS001",
				Severity: Blocker,
				Kind:     c.Kind,
				File:     c.File,
				Line:     c.Line,
				Message:  rs001Message(c),
			})
			// A construct with no backoff at all has nothing for jitter to
			// ride on top of — skip RS002 to avoid a redundant finding.
			findings = append(findings, capFindings(c)...)
			continue
		}

		if c.JitterApplicable && !c.HasJitter {
			findings = append(findings, Finding{
				Code:     "RS002",
				Severity: Blocker,
				Kind:     c.Kind,
				File:     c.File,
				Line:     c.Line,
				Message:  rs002Message(c),
			})
		}

		findings = append(findings, capFindings(c)...)
	}

	sortFindings(findings)
	return findings
}

func capFindings(c Construct) []Finding {
	if c.CapUnbounded {
		return []Finding{{
			Code:     "RS003",
			Severity: Warning,
			Kind:     c.Kind,
			File:     c.File,
			Line:     c.Line,
			Message:  rs003UnboundedMessage(c),
		}}
	}
	if !c.HasCap && !c.CapDefaultSafe {
		return []Finding{{
			Code:     "RS003",
			Severity: Warning,
			Kind:     c.Kind,
			File:     c.File,
			Line:     c.Line,
			Message:  rs003MissingMessage(c),
		}}
	}
	return nil
}

func rs001Message(c Construct) string {
	switch c.Kind {
	case KindRetryGo:
		return "retry.Do call has no exponential backoff configured (no retry.DelayType(retry.BackoffDelay) or equivalent) — every attempt waits the same fixed delay, which synchronizes clients into a retry storm under a shared outage"
	case KindRetryableHTTP:
		return "retryablehttp client has RetryWaitMin == RetryWaitMax — every retry waits the same fixed delay instead of an exponentially growing one, which synchronizes clients into a retry storm under a shared outage"
	case KindHandRolled:
		return "hand-rolled retry loop calls time.Sleep with the same fixed duration on every iteration — no exponential backoff, which synchronizes clients into a retry storm under a shared outage"
	case KindGRPCPolicy:
		return "gRPC retryPolicy has BackoffMultiplier <= 1.0 (or missing) — the wait between attempts never grows, which synchronizes clients into a retry storm under a shared outage"
	default:
		return "retry construct has no exponential backoff configured"
	}
}

func rs002Message(c Construct) string {
	switch c.Kind {
	case KindRetryGo:
		return "retry.Do call has exponential backoff (retry.BackoffDelay) but no jitter combined with it (no retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)) — exact exponential backoff still synchronizes many clients into a retry storm; add RandomDelay"
	default:
		return "retry construct has backoff but no jitter applied on top of it"
	}
}

func rs003UnboundedMessage(c Construct) string {
	switch c.Kind {
	case KindRetryGo:
		return "retry.Attempts(0) means unlimited retries in retry-go — there is no cap on how long a client will keep hammering a failing dependency"
	case KindRetryableHTTP:
		return "RetryMax is set to zero or a negative value — there is no cap on how many times the client will retry a failing request"
	case KindGRPCPolicy:
		return "gRPC retryPolicy MaxAttempts is zero — there is no cap on how many times the client will retry"
	default:
		return "retry construct has an explicit unbounded attempt count"
	}
}

func rs003MissingMessage(c Construct) string {
	switch c.Kind {
	case KindGRPCPolicy:
		return "gRPC retryPolicy has no visible MaxAttempts — the gRPC service config spec treats this as required for the policy to be meaningful; without it, confirm a cap is actually configured elsewhere"
	default:
		return fmt.Sprintf("%s retry construct has no visible maximum-attempts cap in this call site — confirm a cap is actually configured elsewhere", c.Kind)
	}
}
