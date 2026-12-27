resource "hitechcloud_vm_rdns" "example" {
  hostname   = "host.example.vn"
  ip         = "203.0.113.10"
  service_id = "700000258"
  vm_id      = "1"
}
