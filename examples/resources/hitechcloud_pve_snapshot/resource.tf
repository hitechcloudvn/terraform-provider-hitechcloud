resource "hitechcloud_pve_snapshot" "nightly" {
  service_id  = "700000258"
  name        = "nightly"
  description = "Taken by Terraform"
}
