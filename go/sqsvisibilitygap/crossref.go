package main

import "strings"

// LowVisibilityThresholdSeconds is the threshold below which a queue's
// declared VisibilityTimeout is considered "low" for SV002 purposes. 30
// seconds is SQS's own default VisibilityTimeout, chosen because it is the
// value a queue has if nobody configured anything at all — a reasonable,
// documented baseline for "this queue was not deliberately given headroom".
const LowVisibilityThresholdSeconds = 30

// Severity of a finding.
type Severity string

const (
	SeverityBlocker Severity = "blocker"
	SeverityWarning Severity = "warning"
)

// Finding is one SV001/SV002 result for a matched queue/consumer pair.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Queue    Queue    `json:"queue"`
	Consumer Consumer `json:"consumer"`
}

// Pair is one matched queue/consumer cross-reference, with any findings
// against it (empty if the pair is clean).
type Pair struct {
	Queue    Queue     `json:"queue"`
	Consumer Consumer  `json:"consumer"`
	Findings []Finding `json:"findings"`
}

// Report is the full result of a cross-reference run.
type Report struct {
	Pairs              []Pair     `json:"pairs"`
	UnmatchedQueues    []Queue    `json:"unmatched_queues"`
	UnmatchedConsumers []Consumer `json:"unmatched_consumers"`
}

// HasBlockers reports whether any pair carries an SV001 finding.
func (r Report) HasBlockers() bool {
	for _, p := range r.Pairs {
		for _, f := range p.Findings {
			if f.Severity == SeverityBlocker {
				return true
			}
		}
	}
	return false
}

// HasWarnings reports whether any pair carries an SV002 finding.
func (r Report) HasWarnings() bool {
	for _, p := range r.Pairs {
		for _, f := range p.Findings {
			if f.Severity == SeverityWarning {
				return true
			}
		}
	}
	return false
}

// CrossReference matches queues to consumers by best-effort substring
// matching between the queue's logical name / literal queue name and the
// consumer's resolved QueueRef, then evaluates SV001/SV002 against each
// matched pair.
//
// Matching is intentionally permissive (case-insensitive substring in
// either direction) because a Terraform resource name like `orders_dlq`
// commonly appears inside a queue URL/ARN like
// `https://sqs.us-east-1.amazonaws.com/123456789012/orders_dlq`, and an
// exact-match requirement would produce far more false "unmatched" results
// than a real analyzer is useful with. See DETAILS.md for the honest limits
// this implies (e.g. two differently-configured queues sharing a common
// name substring could both "match" the same consumer).
func CrossReference(queues []Queue, consumers []Consumer) Report {
	var report Report
	matchedConsumer := make([]bool, len(consumers))
	matchedQueue := make([]bool, len(queues))

	// Two passes: first the strong signal (literal QueueName), then the
	// weaker fallback (logical resource name substring) only for queues
	// that didn't already find a QueueName match. This keeps a queue whose
	// literal name is a substring of another queue's logical name (e.g.
	// "orders" vs "orders-queue-dlq") from stealing a consumer that a more
	// specific literal match should claim.
	for qi, q := range queues {
		if matchedQueue[qi] || q.QueueName == "" {
			continue
		}
		for ci, c := range consumers {
			if matchedConsumer[ci] {
				continue
			}
			if queueNameMatchesRef(q.QueueName, c.QueueRef) {
				matchedQueue[qi] = true
				matchedConsumer[ci] = true
				report.Pairs = append(report.Pairs, evaluatePair(q, c))
				break
			}
		}
	}
	for qi, q := range queues {
		if matchedQueue[qi] {
			continue
		}
		for ci, c := range consumers {
			if matchedConsumer[ci] {
				continue
			}
			if logicalNameMatchesRef(q.Name, c.QueueRef) {
				matchedQueue[qi] = true
				matchedConsumer[ci] = true
				report.Pairs = append(report.Pairs, evaluatePair(q, c))
				break
			}
		}
	}

	for qi, q := range queues {
		if !matchedQueue[qi] {
			report.UnmatchedQueues = append(report.UnmatchedQueues, q)
		}
	}
	for ci, c := range consumers {
		if !matchedConsumer[ci] {
			report.UnmatchedConsumers = append(report.UnmatchedConsumers, c)
		}
	}

	return report
}

func queueNameMatchesRef(queueName, ref string) bool {
	if ref == "" || queueName == "" {
		return false
	}
	r, n := strings.ToLower(ref), strings.ToLower(queueName)
	return strings.Contains(r, n) || strings.Contains(n, r)
}

func logicalNameMatchesRef(logicalName, ref string) bool {
	if ref == "" || logicalName == "" {
		return false
	}
	return strings.Contains(strings.ToLower(ref), strings.ToLower(logicalName))
}

func evaluatePair(q Queue, c Consumer) Pair {
	pair := Pair{Queue: q, Consumer: c}

	budget, hasBudget := consumerBudgetSeconds(c)

	if hasBudget && q.VisibilityTimeout >= 0 && budget > q.VisibilityTimeout {
		pair.Findings = append(pair.Findings, Finding{
			Code:     "SV001",
			Severity: SeverityBlocker,
			Message:  formatSV001(q, c, budget),
			Queue:    q,
			Consumer: c,
		})
		return pair
	}

	if !hasBudget && q.VisibilityTimeout >= 0 && q.VisibilityTimeout < LowVisibilityThresholdSeconds {
		pair.Findings = append(pair.Findings, Finding{
			Code:     "SV002",
			Severity: SeverityWarning,
			Message:  formatSV002(q, c),
			Queue:    q,
			Consumer: c,
		})
	}

	return pair
}

// consumerBudgetSeconds returns the consumer's processing-time budget
// signal, preferring an explicit VisibilityTimeout override (the strongest
// signal — it is a direct claim about how long processing needs) over a
// context.WithTimeout duration (a softer signal, since the timeout may
// cover more or less than just message handling).
func consumerBudgetSeconds(c Consumer) (int, bool) {
	if c.HasVisibilityOverride {
		return c.VisibilityOverrideSeconds, true
	}
	if c.HasContextTimeout && c.ContextTimeoutSeconds > 0 {
		return c.ContextTimeoutSeconds, true
	}
	return 0, false
}
