terraform {
  backend "gcs" {
    bucket = "my-tf-state"
    prefix = "prod"
  }
}
