locals {
  lab_id = "lab-07"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "bigquery.googleapis.com",
    "firestore.googleapis.com",
    "sqladmin.googleapis.com",
    "storage.googleapis.com",
  ])
  orders_bq_schema = jsonencode([
    { name = "event_id", type = "STRING", mode = "REQUIRED" },
    { name = "event_date", type = "DATE", mode = "REQUIRED" },
    { name = "region", type = "STRING", mode = "REQUIRED" },
    { name = "customer_tier", type = "STRING", mode = "REQUIRED" },
    { name = "amount", type = "FLOAT64", mode = "REQUIRED" },
    { name = "audit_notes", type = "STRING", mode = "NULLABLE" },
  ])
}

resource "random_id" "suffix" {
  byte_length = 3
}

resource "random_id" "db_pass" {
  byte_length = 12
}

resource "google_project_service" "apis" {
  for_each           = local.required_apis
  project            = var.project_id
  service            = each.value
  disable_on_destroy = false
}

# Small Cloud SQL PostgreSQL instance using random_id suffix (avoids 7-day Cloud SQL
# name reuse cooldown) and deletion_protection = false for one-pass terraform destroy.
resource "google_sql_database_instance" "pg" {
  project             = var.project_id
  name                = "ace-lab-07-pg-${random_id.suffix.hex}"
  database_version    = "POSTGRES_15"
  region              = var.region
  deletion_protection = false

  settings {
    tier              = "db-f1-micro"
    edition           = "ENTERPRISE"
    availability_type = "ZONAL"
    disk_type         = "PD_SSD"
    disk_size         = 10
    user_labels       = local.common_labels

    backup_configuration {
      enabled    = true
      start_time = "03:00"
    }

    ip_configuration {
      ipv4_enabled = true
    }
  }

  depends_on = [google_project_service.apis]
}

resource "google_sql_database" "orders_db" {
  project  = var.project_id
  instance = google_sql_database_instance.pg.name
  name     = "ace_orders"
}

resource "google_sql_user" "app_user" {
  project  = var.project_id
  instance = google_sql_database_instance.pg.name
  name     = "ace_app"
  password = "AceLab07-${random_id.db_pass.hex}"
}

# Named Firestore Native database (NEVER touches `(default)`) configured with
# DELETE_PROTECTION_DISABLED and deletion_policy = "DELETE" for clean destroy.
resource "google_firestore_database" "orders_fs" {
  project                 = var.project_id
  name                    = "ace-lab-07-fs-${random_id.suffix.hex}"
  location_id             = var.region
  type                    = "FIRESTORE_NATIVE"
  delete_protection_state = "DELETE_PROTECTION_DISABLED"
  deletion_policy         = "DELETE"

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket" "staging" {
  project                     = var.project_id
  name                        = "ace-lab-07-stage-${random_id.suffix.hex}"
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true
  labels                      = local.common_labels

  depends_on = [google_project_service.apis]
}

# Pre-authorize the Cloud SQL instance SA on the staging bucket for SQL export/import drills
resource "google_storage_bucket_iam_member" "sql_export_import" {
  bucket = google_storage_bucket.staging.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${google_sql_database_instance.pg.service_account_email_address}"
}

resource "google_bigquery_dataset" "analytics" {
  project                    = var.project_id
  dataset_id                 = "ace_lab_07_${random_id.suffix.hex}"
  location                   = "US"
  delete_contents_on_destroy = true
  labels                     = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_bigquery_table" "orders_partitioned" {
  project             = var.project_id
  dataset_id          = google_bigquery_dataset.analytics.dataset_id
  table_id            = "orders_partitioned"
  deletion_protection = false
  labels              = local.common_labels
  schema              = local.orders_bq_schema

  time_partitioning {
    type  = "DAY"
    field = "event_date"
  }

  clustering = ["region", "customer_tier"]
}

resource "google_bigquery_table" "orders_unpartitioned" {
  project             = var.project_id
  dataset_id          = google_bigquery_dataset.analytics.dataset_id
  table_id            = "orders_unpartitioned"
  deletion_protection = false
  labels              = local.common_labels
  schema              = local.orders_bq_schema
}
