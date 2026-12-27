resource "hitechcloud_storage_service" "s3" {
  product_id       = "4100"
  cycle            = "m"
  pay_with_balance = true
}

resource "hitechcloud_s3_bucket" "assets" {
  service_id = hitechcloud_storage_service.s3.id
  name       = "assets"
}

resource "hitechcloud_s3_access_key" "main" {
  service_id = hitechcloud_storage_service.s3.id
}

output "s3_endpoint" {
  value = hitechcloud_storage_service.s3.s3_endpoint
}
