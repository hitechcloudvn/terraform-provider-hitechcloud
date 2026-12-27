data "hitechcloud_group_services" "gpu" {
  group = "gpu"
}

output "gpu_service_ids" {
  value = data.hitechcloud_group_services.gpu.services[*].id
}
