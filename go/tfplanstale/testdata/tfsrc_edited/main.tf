resource "aws_s3_bucket" "example" {
  bucket = "my-example-bucket"
  # added after the plan was generated
  tags = {
    Team = "platform"
  }
}
