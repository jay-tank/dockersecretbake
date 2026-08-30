//go:build ignore

package consumer

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// processImage is a genuine SV001 case: image resizing can take up to 90
// seconds, but the "image-resize-queue" Terraform queue only declares a
// 30-second VisibilityTimeout. sqsvisibilitygap catches this mismatch
// because the context.WithTimeout budget (90s) exceeds the queue's declared
// VisibilityTimeout (30s).
func processImage(client *sqs.Client) {
	queueURL := "https://sqs.us-east-1.amazonaws.com/123456789012/image-resize-queue"
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: &queueURL,
	})
	if err != nil {
		return
	}
	resizeImages(ctx, out)
}

// processWebhook is a clean match: its 60-second processing budget fits
// comfortably inside the "webhook-events-queue" queue's 120-second
// VisibilityTimeout.
func processWebhook(client *sqs.Client) {
	url := "https://sqs.us-east-1.amazonaws.com/123456789012/webhook-events-queue"
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	out, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl: &url,
	})
	if err != nil {
		return
	}
	dispatchWebhook(ctx, out)
}

func resizeImages(ctx context.Context, out *sqs.ReceiveMessageOutput) {
	_ = ctx
	_ = out
}

func dispatchWebhook(ctx context.Context, out *sqs.ReceiveMessageOutput) {
	_ = ctx
	_ = out
}
