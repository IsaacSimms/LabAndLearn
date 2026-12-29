output "bucket_name" {
  description = "Configurable Dual-Region CMEK-encrypted GCS bucket name"
  value       = google_storage_bucket.vault.name
}

output "kms_key_ring_id" {
  description = "Cloud KMS KeyRing resource ID (location: us)"
  value       = google_kms_key_ring.vault_ring.id
}

output "kms_crypto_key_id" {
  description = "Cloud KMS CryptoKey resource ID used for bucket default CMEK"
  value       = google_kms_crypto_key.vault_key.id
}

output "gcs_service_agent_email" {
  description = "Project Cloud Storage Service Agent granted Encrypter/Decrypter on CMEK"
  value       = data.google_storage_project_service_account.gcs_account.email_address
}

output "signer_sa_email" {
  description = "Service account used for keyless V4 Signed URL generation"
  value       = google_service_account.signer_sa.email
}
