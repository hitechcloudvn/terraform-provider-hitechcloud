resource "hitechcloud_dedicated_server" "db" {
  product_id       = "2345"
  cycle            = "a"
  domain           = "db01.example.vn"
  pay_with_balance = false # pay the invoice yourself on my.hitechcloud.vn
  power_state      = "running"
}
