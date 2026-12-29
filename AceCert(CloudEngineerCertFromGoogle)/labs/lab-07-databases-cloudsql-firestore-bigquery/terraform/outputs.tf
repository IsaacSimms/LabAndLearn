output "sql_instance_name" {
  description = "Cloud SQL PostgreSQL instance name"
  value       = google_sql_database_instance.pg.name
}

output "sql_connection_name" {
  description = "PROJECT:REGION:INSTANCE connection string for Cloud SQL Auth Proxy"
  value       = google_sql_database_instance.pg.connection_name
}

output "sql_database_name" {
  description = "PostgreSQL database name"
  value       = google_sql_database.orders_db.name
}

output "sql_user" {
  description = "PostgreSQL application username"
  value       = google_sql_user.app_user.name
}

output "sql_password" {
  description = "Generated PostgreSQL application password"
  value       = google_sql_user.app_user.password
  sensitive   = true
}

output "firestore_database_id" {
  description = "Named Firestore Native database ID (never (default))"
  value       = google_firestore_database.orders_fs.name
}

output "staging_bucket_name" {
  description = "GCS staging bucket for BigQuery batch load & SQL export drills"
  value       = google_storage_bucket.staging.name
}

output "bigquery_dataset_id" {
  description = "BigQuery analytics dataset ID"
  value       = google_bigquery_dataset.analytics.dataset_id
}
