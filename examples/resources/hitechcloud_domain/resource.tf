# Register a domain. WARNING: billable unless ote = true. Destroy only turns auto-renew off.
resource "hitechcloud_domain" "main" {
  name             = "example-terraform.vn"
  years            = 1
  nameservers      = ["ns5.hitechcloud.vn", "ns6.hitechcloud.vn"]
  registrar_lock   = true
  autorenew        = true
  pay_with_balance = true
}

resource "hitechcloud_domain_dns_record" "www" {
  domain_id = hitechcloud_domain.main.id
  name      = "www"
  type      = "A"
  content   = "203.0.113.10"
}

# Transfer an existing domain:
# resource "hitechcloud_domain" "moved" {
#   name     = "example.com"
#   action   = "transfer"
#   epp_code = var.epp_code
# }
