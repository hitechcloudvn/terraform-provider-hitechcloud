resource "hitechcloud_domain_dns_record" "example" {
  content   = "203.0.113.10"
  domain_id = "700000264"
  name      = "example"
  type      = "A"
}
