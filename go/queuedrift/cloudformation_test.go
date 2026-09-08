package main

import "testing"

func TestParseCloudFormationJSON(t *testing.T) {
	queues, err := ParseCloudFormationJSON("testdata/cfn/template.json")
	if err != nil {
		t.Fatalf("ParseCloudFormationJSON: %v", err)
	}
	if len(queues) != 2 {
		t.Fatalf("expected 2 queues, got %d: %+v", len(queues), queues)
	}

	byName := map[string]Queue{}
	for _, q := range queues {
		byName[q.Name] = q
	}

	pq, ok := byName["PaymentsQueue"]
	if !ok {
		t.Fatal("missing PaymentsQueue")
	}
	if pq.QueueName != "payments-queue" || pq.VisibilityTimeout != 60 {
		t.Errorf("PaymentsQueue = %+v", pq)
	}

	dlq, ok := byName["PaymentsQueueDLQ"]
	if !ok {
		t.Fatal("missing PaymentsQueueDLQ")
	}
	if dlq.VisibilityTimeout != 15 {
		t.Errorf("PaymentsQueueDLQ.VisibilityTimeout = %d, want 15", dlq.VisibilityTimeout)
	}

	if _, ok := byName["PaymentsBucket"]; ok {
		t.Error("non-SQS resource PaymentsBucket should not be extracted")
	}
}

func TestParseCloudFormationYAML(t *testing.T) {
	queues, err := ParseCloudFormationYAML("testdata/cfn/template.yaml")
	if err != nil {
		t.Fatalf("ParseCloudFormationYAML: %v", err)
	}
	if len(queues) != 1 {
		t.Fatalf("expected 1 queue, got %d: %+v", len(queues), queues)
	}
	q := queues[0]
	if q.Name != "ShipmentsQueue" {
		t.Errorf("Name = %q, want ShipmentsQueue", q.Name)
	}
	if q.QueueName != "shipments-queue" {
		t.Errorf("QueueName = %q, want shipments-queue", q.QueueName)
	}
	if q.VisibilityTimeout != 45 {
		t.Errorf("VisibilityTimeout = %d, want 45", q.VisibilityTimeout)
	}
}

func TestParseCloudFormationPathDirectory(t *testing.T) {
	queues, err := ParseCloudFormationPath("testdata/cfn")
	if err != nil {
		t.Fatalf("ParseCloudFormationPath: %v", err)
	}
	if len(queues) != 3 {
		t.Fatalf("expected 3 queues (2 JSON + 1 YAML), got %d", len(queues))
	}
}
