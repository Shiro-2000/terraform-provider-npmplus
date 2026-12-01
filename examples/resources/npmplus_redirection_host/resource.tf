resource "npmplus_redirection_host" "old" {
  domain_names        = ["old.example.com"]
  forward_domain_name = "new.example.com"
}
