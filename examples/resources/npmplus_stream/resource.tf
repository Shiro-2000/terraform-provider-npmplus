resource "npmplus_stream" "ssh" {
  incoming_port   = 2222
  forwarding_host = "ssh.internal.example"
  forwarding_port = 22
}
