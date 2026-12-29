locals {
  lab_id = "lab-01"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "storage.googleapis.com",
    "secretmanager.googleapis.com",
  ])
}

resource "random_id" "suffix" {
  byte_length = 3
}

resource "google_project_service" "apis" {
  for_each           = local.required_apis
  project            = var.project_id
  service            = each.value
  disable_on_destroy = false
}

resource "google_project_iam_custom_role" "storage_auditor" {
  project     = var.project_id
  role_id     = "aceLab01StorageAuditor_${random_id.suffix.hex}"
  title       = "ACE Lab 01 Storage Metadata Auditor (${random_id.suffix.hex})"
  description = "Least-privilege custom role allowing bucket metadata get and object listing without payload reads"
  stage       = "GA"
  permissions = [
    "storage.buckets.get",
    "storage.objects.list",
  ]

  depends_on = [google_project_service.apis]
}

resource "google_service_account" "reader_sa" {
  project      = var.project_id
  account_id   = "ace-lab-01-reader-${random_id.suffix.hex}"
  display_name = "ACE Lab 01 Reader Service Account"
  description  = "Keyless service account for prefix-scoped GCS reads and Secret Manager access"

  depends_on = [google_project_service.apis]
}

resource "google_service_account" "writer_sa" {
  project      = var.project_id
  account_id   = "ace-lab-01-writer-${random_id.suffix.hex}"
  display_name = "ACE Lab 01 Writer Service Account"
  description  = "Keyless service account intended strictly for uploading new GCS objects"

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket" "lab_bucket" {
  project                     = var.project_id
  name                        = "ace-lab-01-iam-${random_id.suffix.hex}"
  location                    = var.region
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true
  labels                      = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket_object" "public_report" {
  bucket  = google_storage_bucket.lab_bucket.name
  name    = "public-reports/q4-summary.txt"
  content = "Q4 Summary Report: Readable via IAM Condition on public-reports/ prefix.\n"
}

resource "google_storage_bucket_object" "confidential_payroll" {
  bucket  = google_storage_bucket.lab_bucket.name
  name    = "confidential/payroll.txt"
  content = "RESTRICTED PAYROLL RECORD: Protected by IAM Condition prefix boundary.\n"
}

resource "google_secret_manager_secret" "app_secret" {
  project   = var.project_id
  secret_id = "ace-lab-01-secret-${random_id.suffix.hex}"
  labels    = local.common_labels

  replication {
    auto {}
  }

  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_version" "app_secret_v1" {
  secret      = google_secret_manager_secret.app_secret.id
  secret_data = "ace-lab-01-short-lived-impersonation-verified"
}

resource "google_storage_bucket_iam_member" "reader_custom_auditor" {
  bucket = google_storage_bucket.lab_bucket.name
  role   = google_project_iam_custom_role.storage_auditor.id
  member = "serviceAccount:${google_service_account.reader_sa.email}"
}

resource "google_storage_bucket_iam_member" "reader_conditional_viewer" {
  bucket = google_storage_bucket.lab_bucket.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.reader_sa.email}"

  condition {
    title       = "allow_public_reports_prefix_only"
    description = "Allow object reads strictly inside public-reports/"
    expression  = "resource.name.startsWith(\"projects/_/buckets/${google_storage_bucket.lab_bucket.name}/objects/public-reports/\")"
  }
}

# INTENTIONAL DEFECTS FOR LAB 01 BREAK/FIX:
# 1. Neither reader_sa nor writer_sa grants `roles/iam.serviceAccountTokenCreator` ON the
#    service account to the operator's user identity, so short-lived ADC impersonation fails.
# 2. reader_sa is missing `roles/secretmanager.secretAccessor` on google_secret_manager_secret.app_secret.
# 3. writer_sa is granted overly broad `roles/storage.admin` below instead of least-privilege
#    `roles/storage.objectCreator`.
resource "google_storage_bucket_iam_member" "writer_overprivileged" {
  bucket = google_storage_bucket.lab_bucket.name
  role   = "roles/storage.admin"
  member = "serviceAccount:${google_service_account.writer_sa.email}"
}
