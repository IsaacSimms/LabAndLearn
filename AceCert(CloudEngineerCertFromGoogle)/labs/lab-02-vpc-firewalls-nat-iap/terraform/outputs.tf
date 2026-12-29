output "vpc_name" {
  description = "Custom-mode global VPC name"
  value       = google_compute_network.vpc.name
}

output "frontend_subnet_name" {
  description = "Primary region subnet (starts at 10.20.0.0/24; expand to /22 during lab)"
  value       = google_compute_subnetwork.frontend.name
}

output "backend_subnet_name" {
  description = "Secondary region subnet (10.20.4.0/24)"
  value       = google_compute_subnetwork.backend.name
}

output "iap_firewall_name" {
  description = "Broken IAP SSH firewall rule to fix in place"
  value       = google_compute_firewall.iap_ssh.name
}

output "api_firewall_name" {
  description = "Broken SA-targeted internal API firewall rule to fix in place"
  value       = google_compute_firewall.internal_api.name
}

output "client_vm_name" {
  description = "Private client VM name in primary zone"
  value       = google_compute_instance.client_vm.name
}

output "api_vm_name" {
  description = "Private backend API VM name in secondary zone"
  value       = google_compute_instance.api_vm.name
}

output "api_vm_internal_ip" {
  description = "Private RFC 1918 IPv4 address of api-vm"
  value       = google_compute_instance.api_vm.network_interface[0].network_ip
}

output "client_sa_email" {
  description = "Service account attached to client-vm"
  value       = google_service_account.client_sa.email
}

output "api_sa_email" {
  description = "Service account attached to api-vm"
  value       = google_service_account.api_sa.email
}
