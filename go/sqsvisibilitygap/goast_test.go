package main

import "testing"

func TestParseGoConsumersPath(t *testing.T) {
	consumers, err := ParseGoConsumersPath("testdata/go/consumers.go")
	if err != nil {
		t.Fatalf("ParseGoConsumersPath: %v", err)
	}
	if len(consumers) != 5 {
		t.Fatalf("expected 5 consumers, got %d: %+v", len(consumers), consumers)
	}

	byFunc := map[string]Consumer{}
	for _, c := range consumers {
		byFunc[c.FuncName] = c
	}

	mismatch, ok := byFunc["mismatchConsumer"]
	if !ok {
		t.Fatal("missing mismatchConsumer")
	}
	if !mismatch.HasVisibilityOverride || mismatch.VisibilityOverrideSeconds != 60 {
		t.Errorf("mismatchConsumer = %+v", mismatch)
	}
	if mismatch.QueueRef != "https://sqs.us-east-1.amazonaws.com/123456789012/orders-queue" {
		t.Errorf("mismatchConsumer.QueueRef = %q", mismatch.QueueRef)
	}

	safe, ok := byFunc["safeConsumer"]
	if !ok {
		t.Fatal("missing safeConsumer")
	}
	if !safe.HasVisibilityOverride || safe.VisibilityOverrideSeconds != 45 {
		t.Errorf("safeConsumer = %+v", safe)
	}
	if safe.QueueRef == "" {
		t.Error("safeConsumer.QueueRef should resolve via preceding string variable")
	}

	noSignal, ok := byFunc["noSignalConsumer"]
	if !ok {
		t.Fatal("missing noSignalConsumer")
	}
	if noSignal.HasVisibilityOverride || noSignal.HasContextTimeout {
		t.Errorf("noSignalConsumer should have no budget signal, got %+v", noSignal)
	}

	ctxBudget, ok := byFunc["contextBudgetConsumer"]
	if !ok {
		t.Fatal("missing contextBudgetConsumer")
	}
	if !ctxBudget.HasContextTimeout || ctxBudget.ContextTimeoutSeconds != 5 {
		t.Errorf("contextBudgetConsumer = %+v", ctxBudget)
	}

	unmatched, ok := byFunc["unmatchedConsumer"]
	if !ok {
		t.Fatal("missing unmatchedConsumer")
	}
	if unmatched.QueueRef != "https://sqs.us-east-1.amazonaws.com/123456789012/totally-unrelated-queue" {
		t.Errorf("unmatchedConsumer.QueueRef = %q", unmatched.QueueRef)
	}
}

func TestLiteralDurationSeconds(t *testing.T) {
	consumers, err := ParseGoConsumersPath("testdata/go/consumers.go")
	if err != nil {
		t.Fatalf("ParseGoConsumersPath: %v", err)
	}
	found := false
	for _, c := range consumers {
		if c.FuncName == "contextBudgetConsumer" {
			found = true
			if c.ContextTimeoutSeconds != 5 {
				t.Errorf("ContextTimeoutSeconds = %d, want 5", c.ContextTimeoutSeconds)
			}
		}
	}
	if !found {
		t.Fatal("contextBudgetConsumer not found")
	}
}
