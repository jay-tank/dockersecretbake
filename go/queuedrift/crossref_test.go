package main

import "testing"

func TestCrossReferenceSV001(t *testing.T) {
	queues := []Queue{{Name: "orders", QueueName: "orders-queue", VisibilityTimeout: 30, Source: "q.tf"}}
	consumers := []Consumer{{
		FuncName:                  "worker",
		QueueRef:                  "https://sqs.example.com/acct/orders-queue",
		HasVisibilityOverride:     true,
		VisibilityOverrideSeconds: 60,
		Source:                    "c.go",
		Position:                  10,
	}}

	report := CrossReference(queues, consumers)
	if len(report.Pairs) != 1 {
		t.Fatalf("expected 1 pair, got %d", len(report.Pairs))
	}
	if !report.HasBlockers() {
		t.Fatal("expected a blocker finding")
	}
	if report.Pairs[0].Findings[0].Code != "SV001" {
		t.Errorf("finding code = %s, want SV001", report.Pairs[0].Findings[0].Code)
	}
}

func TestCrossReferenceCleanMatch(t *testing.T) {
	queues := []Queue{{Name: "payments", QueueName: "payments-queue", VisibilityTimeout: 60, Source: "q.json"}}
	consumers := []Consumer{{
		FuncName:                  "worker",
		QueueRef:                  "https://sqs.example.com/acct/payments-queue",
		HasVisibilityOverride:     true,
		VisibilityOverrideSeconds: 45,
		Source:                    "c.go",
		Position:                  5,
	}}

	report := CrossReference(queues, consumers)
	if len(report.Pairs) != 1 {
		t.Fatalf("expected 1 pair, got %d", len(report.Pairs))
	}
	if report.HasBlockers() || report.HasWarnings() {
		t.Fatalf("expected clean pair, got findings: %+v", report.Pairs[0].Findings)
	}
}

func TestCrossReferenceSV002(t *testing.T) {
	queues := []Queue{{Name: "dlq", QueueName: "orders-queue-dlq", VisibilityTimeout: 10, Source: "q.tf"}}
	consumers := []Consumer{{
		FuncName: "worker",
		QueueRef: "https://sqs.example.com/acct/orders-queue-dlq",
		Source:   "c.go",
		Position: 20,
	}}

	report := CrossReference(queues, consumers)
	if len(report.Pairs) != 1 {
		t.Fatalf("expected 1 pair, got %d", len(report.Pairs))
	}
	if report.HasBlockers() {
		t.Fatal("SV002 should not be a blocker")
	}
	if !report.HasWarnings() {
		t.Fatal("expected a warning finding")
	}
	if report.Pairs[0].Findings[0].Code != "SV002" {
		t.Errorf("finding code = %s, want SV002", report.Pairs[0].Findings[0].Code)
	}
}

func TestCrossReferenceUnmatched(t *testing.T) {
	queues := []Queue{{Name: "orders", QueueName: "orders-queue", VisibilityTimeout: 30, Source: "q.tf"}}
	consumers := []Consumer{{
		FuncName: "worker",
		QueueRef: "https://sqs.example.com/acct/totally-unrelated-queue",
		Source:   "c.go",
		Position: 1,
	}}

	report := CrossReference(queues, consumers)
	if len(report.Pairs) != 0 {
		t.Fatalf("expected 0 matched pairs, got %d", len(report.Pairs))
	}
	if len(report.UnmatchedQueues) != 1 || len(report.UnmatchedConsumers) != 1 {
		t.Fatalf("expected 1 unmatched queue and 1 unmatched consumer, got %d/%d",
			len(report.UnmatchedQueues), len(report.UnmatchedConsumers))
	}
}

func TestConsumerBudgetSecondsPrefersOverride(t *testing.T) {
	c := Consumer{
		HasVisibilityOverride:     true,
		VisibilityOverrideSeconds: 20,
		HasContextTimeout:         true,
		ContextTimeoutSeconds:     99,
	}
	budget, ok := consumerBudgetSeconds(c)
	if !ok || budget != 20 {
		t.Errorf("consumerBudgetSeconds = %d, %v; want 20, true", budget, ok)
	}
}
