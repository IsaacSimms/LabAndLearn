output "artifact_registry_repo" {
  description = "Artifact Registry Docker repository ID"
  value       = google_artifact_registry_repository.repo.repository_id
}

output "artifact_registry_prefix" {
  description = "Full Artifact Registry image prefix for Cloud Build submissions"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.repo.repository_id}"
}

output "upload_bucket_name" {
  description = "GCS bucket triggering Eventarc object.v1.finalized CloudEvents"
  value       = google_storage_bucket.uploads.name
}

output "pubsub_topic_name" {
  description = "Primary Pub/Sub events topic"
  value       = google_pubsub_topic.events.name
}

output "dlq_subscription_name" {
  description = "Pull subscription attached to the Dead-Letter Topic"
  value       = google_pubsub_subscription.dlq_pull.name
}

output "ingest_service_name" {
  description = "Cloud Run HTTP ingest API service name"
  value       = google_cloud_run_v2_service.ingest_api.name
}

output "ingest_service_url" {
  description = "HTTPS endpoint of the Cloud Run ingest API"
  value       = google_cloud_run_v2_service.ingest_api.uri
}

output "worker_service_name" {
  description = "Cloud Run event worker service name"
  value       = google_cloud_run_v2_service.event_worker.name
}

output "trigger_sa_email" {
  description = "Service account used by Pub/Sub push & Eventarc (missing roles/run.invoker!)"
  value       = google_service_account.trigger_sa.email
}
