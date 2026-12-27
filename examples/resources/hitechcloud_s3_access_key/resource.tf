resource "hitechcloud_s3_access_key" "main" {
  service_id = "700000260"

  # Changing this value rotates the secret (breaks clients using the old one).
  rotation_trigger = "2027-01"
}

output "s3_secret" {
  value     = hitechcloud_s3_access_key.main.secret_key
  sensitive = true
}
