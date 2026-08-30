package main

import "testing"

func TestParseTerraformFile(t *testing.T) {
	queues, err := ParseTerraformFile("testdata/tf/queues.tf")
	if err != nil {
		t.Fatalf("ParseTerraformFile: %v", err)
	}
	if len(queues) != 3 {
		t.Fatalf("expected 3 queues, got %d: %+v", len(queues), queues)
	}

	byName := map[string]Queue{}
	for _, q := range queues {
		byName[q.Name] = q
	}

	orders, ok := byName["orders"]
	if !ok {
		t.Fatal("missing orders queue")
	}
	if orders.QueueName != "orders-queue" {
		t.Errorf("orders.QueueName = %q, want orders-queue", orders.QueueName)
	}
	if orders.VisibilityTimeout != 30 {
		t.Errorf("orders.VisibilityTimeout = %d, want 30", orders.VisibilityTimeout)
	}

	dlq, ok := byName["orders_dlq"]
	if !ok {
		t.Fatal("missing orders_dlq queue")
	}
	if dlq.VisibilityTimeout != 10 {
		t.Errorf("orders_dlq.VisibilityTimeout = %d, want 10", dlq.VisibilityTimeout)
	}

	noVis, ok := byName["no_visibility_set"]
	if !ok {
		t.Fatal("missing no_visibility_set queue")
	}
	if noVis.VisibilityTimeout != -1 {
		t.Errorf("no_visibility_set.VisibilityTimeout = %d, want -1 (unset sentinel)", noVis.VisibilityTimeout)
	}
}

func TestParseTerraformPathDirectory(t *testing.T) {
	queues, err := ParseTerraformPath("testdata/tf")
	if err != nil {
		t.Fatalf("ParseTerraformPath: %v", err)
	}
	if len(queues) != 3 {
		t.Fatalf("expected 3 queues from directory scan, got %d", len(queues))
	}
}

func TestParseTerraformFileNoQueues(t *testing.T) {
	path := t.TempDir() + "/empty.tf"
	if err := writeFile(path, "resource \"aws_s3_bucket\" \"x\" {\n  bucket = \"foo\"\n}\n"); err != nil {
		t.Fatal(err)
	}
	queues, err := ParseTerraformFile(path)
	if err != nil {
		t.Fatalf("ParseTerraformFile: %v", err)
	}
	if len(queues) != 0 {
		t.Fatalf("expected 0 queues, got %d", len(queues))
	}
}
