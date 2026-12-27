data "hitechcloud_order_quote" "vps" {
  product_id = "3028"
  cycle      = "m"
}

output "total" {
  value = data.hitechcloud_order_quote.vps.total
}
