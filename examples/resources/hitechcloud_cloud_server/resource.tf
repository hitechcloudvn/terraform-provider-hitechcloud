data "hitechcloud_product" "vps" {
  category_id = "12"
  name        = "Cloud VPS Basic"
}

resource "hitechcloud_cloud_server" "web" {
  product_id       = data.hitechcloud_product.vps.id
  cycle            = "m"
  domain           = "web01.example.vn"
  custom           = { "os" = "ubuntu-24.04" } # option IDs from data.hitechcloud_product.vps.config_json
  label            = "web01"
  pay_with_balance = true
  wait_for_active  = true

  power_state = "running"

  # Changing reinstall_trigger reinstalls the OS (wipes the disk).
  # reinstall_template = "ubuntu-24.04"
  # reinstall_trigger  = "2027-01-01"
}

resource "hitechcloud_pve_snapshot" "before_upgrade" {
  service_id = hitechcloud_cloud_server.web.id
  name       = "before-upgrade"
}
