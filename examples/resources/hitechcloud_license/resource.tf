resource "hitechcloud_license" "cpanel" {
  product_id       = "700"
  cycle            = "m"
  custom           = { "ip" = "203.0.113.10" }
  pay_with_balance = true
}

output "license_key" {
  value     = hitechcloud_license.cpanel.license_key
  sensitive = true
}
