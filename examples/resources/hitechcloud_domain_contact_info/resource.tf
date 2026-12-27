resource "hitechcloud_domain_contact_info" "example" {
  contact_info = jsonencode({ firstname = "An" })
  domain_id    = "700000264"
}
