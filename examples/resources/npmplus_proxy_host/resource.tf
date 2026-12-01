resource "npmplus_proxy_host" "app" {
  domain_names   = ["app.example.com"]
  forward_scheme = "http"
  forward_host   = "app.internal.example"
  forward_port   = 8080

  allow_websocket_upgrade = true
  block_exploits          = true
}
