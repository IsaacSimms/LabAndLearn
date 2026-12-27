output "vpc_alpha_name" {
  description = "Source VPC hosting ops-vm (peered one-way to vpc_beta)"
  value       = google_compute_network.vpc_alpha.name
}

output "vpc_beta_name" {
  description = "Peer VPC hosting peer-vm (missing reciprocal peering leg!)"
  value       = google_compute_network.vpc_beta.name
}

output "ops_vm_name" {
  description = "Compute Engine VM in vpc-alpha running Google Cloud Ops Agent"
  value       = google_compute_instance.ops_vm.name
}

output "peer_vm_name" {
  description = "Target Compute Engine VM in vpc-beta serving TCP 8080"
  value       = google_compute_instance.peer_vm.name
}

output "peer_vm_internal_ip" {
  description = "Internal IPv4 of peer-vm inside vpc-beta (10.80.2.x)"
  value       = google_compute_instance.peer_vm.network_interface[0].network_ip
}

output "artifact_registry_prefix" {
  description = "Artifact Registry image prefix for Cloud Build"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.repo.repository_id}"
}

output "traced_service_name" {
  description = "Cloud Run traced-api service name"
  value       = google_cloud_run_v2_service.traced_api.name
}

output "traced_service_url" {
  description = "HTTPS endpoint of traced-api"
  value       = google_cloud_run_v2_service.traced_api.uri
}

output "log_sink_name" {
  description = "Log Router Sink exporting severity>=ERROR logs to BigQuery"
  value       = google_logging_project_sink.error_sink.name
}

output "error_bigquery_dataset" {
  description = "BigQuery dataset receiving exported ERROR logs from Log Router"
  value       = google_bigquery_dataset.error_logs.dataset_id
}

output "log_metric_name" {
  description = "Custom log-based counter metric name"
  value       = google_logging_metric.checkout_errors.name
}

output "alert_policy_name" {
  description = "Cloud Monitoring Alerting Policy resource ID"
  value       = google_monitoring_alert_policy.checkout_error_alert.name
}
