output "project_id" {
  description = "Target GCP Project ID"
  value       = var.project_id
}

output "custom_role_id" {
  description = "Short ID of the project-level custom IAM role"
  value       = google_project_iam_custom_role.storage_auditor.role_id
}

output "custom_role_name" {
  description = "Full resource name of the custom IAM role"
  value       = google_project_iam_custom_role.storage_auditor.id
}

output "reader_sa_email" {
  description = "Email of the reader service account"
  value       = google_service_account.reader_sa.email
}

output "writer_sa_email" {
  description = "Email of the writer service account"
  value       = google_service_account.writer_sa.email
}

output "bucket_name" {
  description = "GCS bucket configured with UBLA and conditional IAM"
  value       = google_storage_bucket.lab_bucket.name
}

output "secret_id" {
  description = "Secret Manager secret ID"
  value       = google_secret_manager_secret.app_secret.secret_id
}
