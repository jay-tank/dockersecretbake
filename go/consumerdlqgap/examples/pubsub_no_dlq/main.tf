resource "google_pubsub_subscription" "orders_sub" {
  name  = "orders-sub"
  topic = "projects/example/topics/orders"

  ack_deadline_seconds = 20
}
