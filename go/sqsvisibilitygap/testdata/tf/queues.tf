resource "aws_sqs_queue" "orders" {
  name                       = "orders-queue"
  visibility_timeout_seconds = 30
  message_retention_seconds  = 86400
}

resource "aws_sqs_queue" "orders_dlq" {
  name                       = "orders-queue-dlq"
  visibility_timeout_seconds = 10
}

resource "aws_sqs_queue" "no_visibility_set" {
  name = "default-timeout-queue"
}
