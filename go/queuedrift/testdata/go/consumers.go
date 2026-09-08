package fixtures

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// mismatchConsumer sets an explicit VisibilityTimeout override (60s) larger
// than the "orders-queue" Terraform queue's declared 30s -- an SV001 case.
func mismatchConsumer(client *sqs.Client) {
	ctx := context.Background()
	out, _ := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:          strPtr("https://sqs.us-east-1.amazonaws.com/123456789012/orders-queue"),
		VisibilityTimeout: 60,
	})
	_ = out
}

// safeConsumer sets an explicit VisibilityTimeout override (45s) that is
// within the "payments-queue" CloudFormation queue's declared 60s -- a clean
// match.
func safeConsumer(client *sqs.Client) {
	ctx := context.Background()
	queueURL := "https://sqs.us-east-1.amazonaws.com/123456789012/payments-queue"
	out, _ := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:          strPtr(queueURL),
		VisibilityTimeout: 45,
	})
	_ = out
}

// noSignalConsumer reads from "orders-queue-dlq" (declared VisibilityTimeout
// 10s, below the low-visibility threshold) with no VisibilityTimeout
// override and no context.WithTimeout -- an SV002 case.
func noSignalConsumer(client *sqs.Client) {
	ctx := context.Background()
	out, _ := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: strPtr("https://sqs.us-east-1.amazonaws.com/123456789012/orders-queue-dlq"),
	})
	_ = out
}

// contextBudgetConsumer derives a processing budget from context.WithTimeout
// (5 seconds) rather than an explicit VisibilityTimeout override, used
// against the "shipments-queue" CloudFormation YAML queue (declared 45s) --
// a clean match exercising the context-timeout signal path.
func contextBudgetConsumer(client *sqs.Client) {
	parent := context.Background()
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()

	out, _ := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: strPtr("https://sqs.us-east-1.amazonaws.com/123456789012/shipments-queue"),
	})
	handle(ctx, out)
}

// unmatchedConsumer references a queue name that does not correspond to any
// declared IaC resource in this fixture set, exercising the "unmatched
// consumer" reporting path.
func unmatchedConsumer(client *sqs.Client) {
	ctx := context.Background()
	out, _ := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: strPtr("https://sqs.us-east-1.amazonaws.com/123456789012/totally-unrelated-queue"),
	})
	_ = out
}

func strPtr(s string) *string { return &s }

func handle(ctx context.Context, out *sqs.ReceiveMessageOutput) {
	_ = ctx
	_ = out
}
