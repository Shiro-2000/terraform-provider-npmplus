resource "npmplus_access_list" "internal" {
  name = "internal"

  basic_auth = [{
    username = "admin"
    password = var.basic_auth_password
  }]

  clients = [{
    address   = "192.0.2.0/24"
    directive = "allow"
  }]
}

variable "basic_auth_password" {
  type      = string
  sensitive = true
}
