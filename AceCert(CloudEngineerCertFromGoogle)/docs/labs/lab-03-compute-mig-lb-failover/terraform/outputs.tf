output "lb_ip_address" {
  description = "Global anycast IPv4 address of the External Application Load Balancer"
  value       = google_compute_global_address.lb_ip.address
}

output "lb_url" {
  description = "HTTP endpoint of the Global External Application Load Balancer"
  value       = "http://${google_compute_global_address.lb_ip.address}"
}

output "health_check_firewall_name" {
  description = "Broken health-check firewall rule to fix in place"
  value       = google_compute_firewall.allow_health_check.name
}

output "mig_name" {
  description = "Regional Managed Instance Group name"
  value       = google_compute_region_instance_group_manager.web_mig.name
}

output "backend_service_name" {
  description = "Global Backend Service fronting the Regional MIG"
  value       = google_compute_backend_service.web_backend.name
}

output "template_v1_self_link" {
  description = "Regional Instance Template v1 self_link"
  value       = google_compute_region_instance_template.web_tpl_v1.self_link
}

output "template_v2_self_link" {
  description = "Regional Instance Template v2 self_link (use for rolling update drill)"
  value       = google_compute_region_instance_template.web_tpl_v2.self_link
}

output "data_disk_name" {
  description = "Auxiliary 10 GB pd-balanced disk for snapshot & resize drill"
  value       = google_compute_disk.data_disk.name
}

output "storage_vm_name" {
  description = "Auxiliary VM attached to data_disk_name"
  value       = google_compute_instance.storage_vm.name
}
