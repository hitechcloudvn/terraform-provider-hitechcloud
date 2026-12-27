data "hitechcloud_pbs" "backup" {
  service_id = "1"
}

output "pbs_usage" {
  value = data.hitechcloud_pbs.backup.usage
}
