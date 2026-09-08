package main

import "testing"

func TestRenderTextZeroPairs(t *testing.T) {
	report := Report{
		UnmatchedQueues:    []Queue{{Name: "orders", Source: "q.tf", VisibilityTimeout: 30}},
		UnmatchedConsumers: []Consumer{{FuncName: "worker", Source: "c.go", Position: 1}},
	}
	text := RenderText(report)
	if !contains(text, "0 queue/consumer pairs matched") {
		t.Errorf("expected explicit zero-pairs message, got:\n%s", text)
	}
	if !contains(text, "UNMATCHED QUEUES") || !contains(text, "UNMATCHED CONSUMERS") {
		t.Errorf("expected unmatched sections, got:\n%s", text)
	}
}

func TestRenderTextFindingsAndClean(t *testing.T) {
	blockerQueue := Queue{Name: "orders", VisibilityTimeout: 30, Source: "q.tf"}
	blockerConsumer := Consumer{FuncName: "w1", HasVisibilityOverride: true, VisibilityOverrideSeconds: 60, Source: "c.go", Position: 1}
	cleanQueue := Queue{Name: "payments", VisibilityTimeout: 60, Source: "q.json"}
	cleanConsumer := Consumer{FuncName: "w2", HasVisibilityOverride: true, VisibilityOverrideSeconds: 45, Source: "c.go", Position: 2}

	report := CrossReference(
		[]Queue{blockerQueue, cleanQueue},
		[]Consumer{
			{FuncName: blockerConsumer.FuncName, QueueRef: "orders", HasVisibilityOverride: true, VisibilityOverrideSeconds: 60, Source: "c.go", Position: 1},
			{FuncName: cleanConsumer.FuncName, QueueRef: "payments", HasVisibilityOverride: true, VisibilityOverrideSeconds: 45, Source: "c.go", Position: 2},
		},
	)

	text := RenderText(report)
	if !contains(text, "SV001") {
		t.Errorf("expected SV001 in output, got:\n%s", text)
	}
	if !contains(text, "CLEAN MATCHES") {
		t.Errorf("expected clean matches section, got:\n%s", text)
	}
}

func TestRenderJSON(t *testing.T) {
	report := Report{}
	out, err := RenderJSON(report)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if !contains(out, `"pairs"`) {
		t.Errorf("expected JSON with pairs key, got: %s", out)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
