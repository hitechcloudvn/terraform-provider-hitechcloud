data "hitechcloud_cloudns_zones" "dns" {
  service_id = "123456"
}

resource "hitechcloud_cloudns_record" "mx" {
  service_id = "123456"
  zone       = "example.vn"
  type       = "MX"
  name       = "@"
  content    = "mail.example.vn"
  priority   = "10"
  ttl        = "3600"
}
