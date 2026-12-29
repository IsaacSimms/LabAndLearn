output "cluster_name" {
  description = "Single-zone GKE Standard cluster name"
  value       = google_container_cluster.primary.name
}

output "cluster_zone" {
  description = "Zone hosting the GKE Standard cluster"
  value       = google_container_cluster.primary.location
}

output "workload_pool" {
  description = "GKE Workload Identity Pool identifier"
  value       = "${var.project_id}.svc.id.goog"
}

output "artifact_registry_prefix" {
  description = "Artifact Registry image prefix for Cloud Build"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.repo.repository_id}"
}

output "bucket_name" {
  description = "Private GCS bucket read by gcs-reader Pod"
  value       = google_storage_bucket.private_data.name
}

output "app_gsa_email" {
  description = "Google Service Account holding roles/storage.objectViewer on bucket_name"
  value       = google_service_account.app_gsa.email
}

output "node_sa_email" {
  description = "Least-privilege GKE node pool SA (holds roles/artifactregistry.reader)"
  value       = google_service_account.node_sa.email
}
