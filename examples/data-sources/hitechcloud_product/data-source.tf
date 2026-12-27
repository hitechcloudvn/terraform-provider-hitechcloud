data "hitechcloud_product" "vps" {
  category_id = "12"
  name        = "Cloud VPS Basic"
}

output "cycles" {
  value = data.hitechcloud_product.vps.cycles
}
