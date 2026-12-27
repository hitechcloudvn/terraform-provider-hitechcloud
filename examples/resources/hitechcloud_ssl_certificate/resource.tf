data "hitechcloud_ssl_products" "all" {}

resource "hitechcloud_ssl_certificate" "www" {
  product_id       = data.hitechcloud_ssl_products.all.products[0].id
  csr              = file("${path.module}/www.csr")
  years            = 1
  approver_email   = "admin@example.vn"
  pay_with_balance = true
}
