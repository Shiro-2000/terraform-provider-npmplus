terraform {
  required_providers {
    npmplus = {
      source = "shiro-2000/npmplus"
    }
  }
}

# Credentials can also come from NPMPLUS_URL, NPMPLUS_USERNAME and NPMPLUS_PASSWORD.
provider "npmplus" {
  url      = "https://npm.example.com:81"
  username = "admin@example.com"
  password = var.npmplus_password
}

variable "npmplus_password" {
  type      = string
  sensitive = true
}
