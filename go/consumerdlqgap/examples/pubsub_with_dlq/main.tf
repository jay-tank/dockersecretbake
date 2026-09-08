resource "google_pubsub_subscription" "orders_sub" {
  name  = "orders-sub"
  topic = "projects/example/topics/orders"

  dead_letter_policy {
    dead_letter_topic     = "projects/example/topics/orders-dlq"
    max_delivery_attempts = 5
  }
}
