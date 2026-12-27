resource "hitechcloud_ai_ssh_key" "example" {
  name       = "example"
  public_key = file("~/.ssh/id_ed25519.pub")
  service_id = "700000258"
}
