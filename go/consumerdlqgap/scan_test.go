package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanTFSQS_NoRedrive(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.tf", `resource "aws_sqs_queue" "orders" {
  name = "orders"
}
`)
	res, err := scanTFSQS(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=false, got %+v", res)
	}
}

func TestScanTFSQS_WithRedrive(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.tf", `resource "aws_sqs_queue" "orders" {
  name = "orders"
  redrive_policy = jsonencode({
    deadLetterTargetArn = "arn:aws:sqs:us-east-1:123:orders-dlq"
    maxReceiveCount     = 5
  })
}
`)
	res, err := scanTFSQS(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || !res[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=true, got %+v", res)
	}
}

func TestScanTFSQS_DLQNameIgnored(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.tf", `resource "aws_sqs_queue" "orders_dlq" {
  name = "orders-dlq"
}
`)
	res, err := scanTFSQS(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || !res[0].Ignored {
		t.Fatalf("expected the DLQ-named queue itself to be marked ignored, got %+v", res)
	}
}

func TestScanCFNSQS_NoRedrive(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "template.yaml", `Resources:
  OrdersQueue:
    Type: AWS::SQS::Queue
    Properties:
      QueueName: orders
`)
	res, err := scanCFNSQS(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=false, got %+v", res)
	}
}

func TestScanCFNSQS_WithRedrive(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "template.yaml", `Resources:
  OrdersQueue:
    Type: AWS::SQS::Queue
    Properties:
      QueueName: orders
      RedrivePolicy:
        deadLetterTargetArn: !GetAtt OrdersDLQ.Arn
        maxReceiveCount: 5
`)
	res, err := scanCFNSQS(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || !res[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=true, got %+v", res)
	}
}

func TestScanTFPubsub(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.tf", `resource "google_pubsub_subscription" "orders_sub" {
  name  = "orders-sub"
  topic = "orders"
}
`)
	res, err := scanTFPubsub(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=false, got %+v", res)
	}

	dir2 := t.TempDir()
	writeFile(t, dir2, "main.tf", `resource "google_pubsub_subscription" "orders_sub" {
  name  = "orders-sub"
  topic = "orders"
  dead_letter_policy {
    dead_letter_topic     = "orders-dlq"
    max_delivery_attempts = 5
  }
}
`)
	res2, err := scanTFPubsub(dir2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res2) != 1 || !res2[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=true, got %+v", res2)
	}
}

func TestScanRabbitMQ_Python(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "consumer.py", `channel.queue_declare(queue='orders', durable=True)
`)
	res, err := scanRabbitMQ(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].HasDLQ || res[0].Name != "orders" {
		t.Fatalf("expected 1 resource named orders with HasDLQ=false, got %+v", res)
	}

	dir2 := t.TempDir()
	writeFile(t, dir2, "consumer.py", `channel.queue_declare(queue='orders', arguments={'x-dead-letter-exchange': 'dlx'})
`)
	res2, err := scanRabbitMQ(dir2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res2) != 1 || !res2[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=true, got %+v", res2)
	}
}

func TestScanRabbitMQ_Go(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "consumer.go", `package main

func setup() {
	ch.QueueDeclare(
		"orders",
		true,
		false,
		false,
		false,
		nil,
	)
}
`)
	res, err := scanRabbitMQ(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=false, got %+v", res)
	}
}

func TestScanKafkaSource(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "consumer.py", `msg = c.poll(1.0)
try:
    process(msg.value())
except Exception as e:
    print(e)
`)
	res, err := scanKafkaSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=false, got %+v", res)
	}

	dir2 := t.TempDir()
	writeFile(t, dir2, "consumer.py", `msg = c.poll(1.0)
try:
    process(msg.value())
except Exception as e:
    producer.produce('orders-dlq', msg.value())
`)
	res2, err := scanKafkaSource(dir2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res2) != 1 || !res2[0].HasDLQ {
		t.Fatalf("expected 1 resource with HasDLQ=true, got %+v", res2)
	}
}

func TestScanKafkaSource_NoConsumeMarker(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "unrelated.py", `def foo():
    return 1
`)
	res, err := scanKafkaSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 0 {
		t.Fatalf("expected no resources for unrelated file, got %+v", res)
	}
}

func TestIgnoreFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".consumerdlqgapignore", "legacy/*.tf\n")
	writeFile(t, dir, "legacy/main.tf", `resource "aws_sqs_queue" "orders" {
  name = "orders"
}
`)
	res, err := ScanAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.File == filepath.Join("legacy", "main.tf") && !r.Ignored {
			t.Fatalf("expected legacy/main.tf resource to be ignored via .consumerdlqgapignore, got %+v", r)
		}
	}
}

func TestInlineIgnoreComment(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.tf", `resource "aws_sqs_queue" "orders" { // consumerdlqgap:ignore
  name = "orders"
}
`)
	res, err := scanTFSQS(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || !res[0].Ignored {
		t.Fatalf("expected resource to be ignored via inline comment, got %+v", res)
	}
}
