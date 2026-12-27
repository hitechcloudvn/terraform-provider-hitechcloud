# Order any product by ID (see hitechcloud_product / hitechcloud_order_quote).
# WARNING: this places a real, billable order unless the provider uses ote = true.
data "hitechcloud_order_quote" "backup" {
  product_id = "1234"
  cycle      = "m"
}

resource "hitechcloud_service" "backup" {
  product_id       = "1234"
  cycle            = "m"
  label            = "offsite-backup"
  pay_with_balance = true

  # Destroy sends a cancellation request at the end of the billing period.
  cancel_immediately = false
}

output "monthly_price" {
  value = data.hitechcloud_order_quote.backup.total
}
