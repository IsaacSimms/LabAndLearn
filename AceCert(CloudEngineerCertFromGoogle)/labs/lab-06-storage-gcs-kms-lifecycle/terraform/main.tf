locals {
  lab_id = "lab-06"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "cloudkms.googleapis.com",
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "storage.googleapis.com",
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

data "google_storage_project_service_account" "gcs_account" {
  project    = var.project_id
  depends_on = [google_project_service.apis]
}

# Cloud KMS location MUST align with the bucket location ("us" multi-region covers a
# configurable dual-region bucket placed inside US: US-CENTRAL1 + US-EAST1).
# NOTE ON TEARDOWN: GCP never permits deleting KMS KeyRings; empty KeyRings cost $0.00/mo,
# and random_id.suffix avoids collisions on future re-runs.
resource "google_kms_key_ring" "vault_ring" {
  project  = var.project_id
  name     = "ace-lab-06-ring-${random_id.suffix.hex}"
  location = "us"

  depends_on = [google_project_service.apis]
}

resource "google_kms_crypto_key" "vault_key" {
  name                       = "ace-lab-06-key-${random_id.suffix.hex}"
  key_ring                   = google_kms_key_ring.vault_ring.id
  rotation_period            = "7776000s"
  destroy_scheduled_duration = "86400s"
  labels                     = local.common_labels
}

# Critical CMEK Prerequisite: Grant the project's Cloud Storage Service Agent
# roles/cloudkms.cryptoKeyEncrypterDecrypter BEFORE creating the CMEK-encrypted bucket.
resource "google_kms_crypto_key_iam_member" "gcs_cmek_binding" {
  crypto_key_id = google_kms_crypto_key.vault_key.id
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = "serviceAccount:${data.google_storage_project_service_account.gcs_account.email_address}"
}

resource "google_storage_bucket" "vault" {
  project                     = var.project_id
  name                        = "ace-lab-06-vault-${random_id.suffix.hex}"
  location                    = "US"
  storage_class               = "STANDARD"
  rpo                         = "ASYNC_TURBO"
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true
  labels                      = local.common_labels

  custom_placement_config {
    data_locations = [
      upper(var.region),
      upper(var.secondary_region),
    ]
  }

  encryption {
    default_kms_key_name = google_kms_crypto_key.vault_key.id
  }

  versioning {
    enabled = true
  }

  soft_delete_policy {
    retention_duration_seconds = 604800
  }

  lifecycle_rule {
    condition {
      age                   = 30
      matches_storage_class = ["STANDARD"]
    }
    action {
      type          = "SetStorageClass"
      storage_class = "NEARLINE"
    }
  }

  lifecycle_rule {
    condition {
      age                   = 90
      matches_storage_class = ["NEARLINE"]
    }
    action {
      type          = "SetStorageClass"
      storage_class = "COLDLINE"
    }
  }

  lifecycle_rule {
    condition {
      days_since_noncurrent_time = 30
      with_state                 = "ARCHIVED"
    }
    action {
      type = "Delete"
    }
  }

  depends_on = [google_kms_crypto_key_iam_member.gcs_cmek_binding]
}

# Dedicated service account for keyless V4 Signed URL generation (via signBlob impersonation)
resource "google_service_account" "signer_sa" {
  project      = var.project_id
  account_id   = "ace-lab-06-signer-${random_id.suffix.hex}"
  display_name = "ACE Lab 06 Keyless V4 Signed URL Signer SA"

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket_iam_member" "signer_viewer" {
  bucket = google_storage_bucket.vault.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.signer_sa.email}"
}
