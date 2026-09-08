resource "aws_sqs_queue" "image_resize" {
  name                       = "image-resize-queue"
  visibility_timeout_seconds = 30
}

resource "aws_sqs_queue" "webhook_events" {
  name                       = "webhook-events-queue"
  visibility_timeout_seconds = 120
}
