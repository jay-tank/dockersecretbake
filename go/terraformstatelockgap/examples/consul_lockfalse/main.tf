terraform {
  backend "consul" {
    address = "consul.example.com:8500"
    path    = "terraform/myproject/state"
    lock    = false
  }
}
