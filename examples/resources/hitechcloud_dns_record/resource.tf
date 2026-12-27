resource "hitechcloud_dns_record" "example" {
  content    = "203.0.113.10"
  name       = "example"
  service_id = "700000258"
  type       = "A"
  zone_id    = "1"
}
