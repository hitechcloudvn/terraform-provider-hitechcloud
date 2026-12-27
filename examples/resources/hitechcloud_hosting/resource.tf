resource "hitechcloud_hosting" "site" {
  product_id       = "500"
  domain           = "example.vn"
  cycle            = "a"
  pay_with_balance = true
}
