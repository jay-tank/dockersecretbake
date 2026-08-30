package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func formatSV001(q Queue, c Consumer, budgetSeconds int) string {
	signal := "explicit VisibilityTimeout override"
	if !c.HasVisibilityOverride {
		signal = "context.WithTimeout budget"
	}
	return fmt.Sprintf(
		"queue %q (%s) declares VisibilityTimeout=%ds, but consumer %s (%s:%d) has a %s of %ds — "+
			"if processing takes longer than %ds, SQS will make the message visible to another "+
			"consumer before this one finishes, causing duplicate processing",
		q.Name, q.Source, q.VisibilityTimeout, c.FuncName, c.Source, c.Position, signal, budgetSeconds, q.VisibilityTimeout,
	)
}

func formatSV002(q Queue, c Consumer) string {
	return fmt.Sprintf(
		"queue %q (%s) declares a low VisibilityTimeout=%ds (< %ds default) and consumer %s (%s:%d) "+
			"has no detected processing-time budget (no VisibilityTimeout override, no context.WithTimeout) — "+
			"unable to confirm the consumer won't exceed the visibility window",
		q.Name, q.Source, q.VisibilityTimeout, LowVisibilityThresholdSeconds, c.FuncName, c.Source, c.Position,
	)
}

// RenderJSON renders the full report as indented JSON.
func RenderJSON(r Report) (string, error) {
	out, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// RenderText renders the full report as human-readable text, clearly
// separating clean matches, findings, and unmatched items.
func RenderText(r Report) string {
	var b strings.Builder

	var clean []Pair
	var withFindings []Pair
	for _, p := range r.Pairs {
		if len(p.Findings) == 0 {
			clean = append(clean, p)
		} else {
			withFindings = append(withFindings, p)
		}
	}

	fmt.Fprintf(&b, "sqsvisibilitygap report\n")
	fmt.Fprintf(&b, "  %d queue(s), %d consumer(s), %d pair(s) matched\n\n",
		len(r.Pairs)+len(r.UnmatchedQueues), len(r.Pairs)+len(r.UnmatchedConsumers), len(r.Pairs))

	if len(r.Pairs) == 0 {
		fmt.Fprintf(&b, "0 queue/consumer pairs matched — no cross-reference could be made between the "+
			"provided IaC and Go source (see unmatched items below). This is reported explicitly, not as "+
			"a clean/error result.\n\n")
	}

	if len(withFindings) > 0 {
		fmt.Fprintf(&b, "FINDINGS (%d)\n", len(withFindings))
		for _, p := range withFindings {
			for _, f := range p.Findings {
				fmt.Fprintf(&b, "  [%s] (%s) %s\n", f.Code, f.Severity, f.Message)
			}
		}
		b.WriteString("\n")
	}

	if len(clean) > 0 {
		fmt.Fprintf(&b, "CLEAN MATCHES (%d)\n", len(clean))
		for _, p := range clean {
			budget, hasBudget := consumerBudgetSeconds(p.Consumer)
			budgetDesc := "no processing-time signal detected"
			if hasBudget {
				budgetDesc = fmt.Sprintf("budget=%ds", budget)
			}
			fmt.Fprintf(&b, "  queue %q (VisibilityTimeout=%ds) <-> consumer %s (%s:%d, %s)\n",
				p.Queue.Name, p.Queue.VisibilityTimeout, p.Consumer.FuncName, p.Consumer.Source, p.Consumer.Position, budgetDesc)
		}
		b.WriteString("\n")
	}

	if len(r.UnmatchedQueues) > 0 {
		fmt.Fprintf(&b, "UNMATCHED QUEUES (%d) — declared in IaC but no consumer could be cross-referenced\n", len(r.UnmatchedQueues))
		for _, q := range r.UnmatchedQueues {
			fmt.Fprintf(&b, "  queue %q (%s, VisibilityTimeout=%ds)\n", q.Name, q.Source, q.VisibilityTimeout)
		}
		b.WriteString("\n")
	}

	if len(r.UnmatchedConsumers) > 0 {
		fmt.Fprintf(&b, "UNMATCHED CONSUMERS (%d) — found in Go source but no queue could be cross-referenced\n", len(r.UnmatchedConsumers))
		for _, c := range r.UnmatchedConsumers {
			ref := c.QueueRef
			if ref == "" {
				ref = "(no queue reference resolved)"
			}
			fmt.Fprintf(&b, "  consumer %s (%s:%d), queue ref: %s\n", c.FuncName, c.Source, c.Position, ref)
		}
	}

	return strings.TrimRight(b.String(), "\n") + "\n"
}
