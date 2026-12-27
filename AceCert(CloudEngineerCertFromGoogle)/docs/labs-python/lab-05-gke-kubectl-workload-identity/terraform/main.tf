locals {
  lab_id = "lab-05"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "artifactregistry.googleapis.com",
    "cloudbuild.googleapis.com",
    "compute.googleapis.com",
    "container.googleapis.com",
    "iam.googleapis.com",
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

resource "google_compute_network" "gke_vpc" {
  project                 = var.project_id
  name                    = "ace-lab-05-vpc-${random_id.suffix.hex}"
  auto_create_subnetworks = false

  depends_on = [google_project_service.apis]
}

resource "google_compute_subnetwork" "gke_subnet" {
  project                  = var.project_id
  name                     = "ace-lab-05-subnet-${random_id.suffix.hex}"
  region                   = var.region
  network                  = google_compute_network.gke_vpc.id
  ip_cidr_range            = "10.50.0.0/24"
  private_ip_google_access = true

  secondary_ip_range {
    range_name    = "pods-range"
    ip_cidr_range = "10.51.0.0/16"
  }

  secondary_ip_range {
    range_name    = "services-range"
    ip_cidr_range = "10.52.0.0/20"
  }
}

resource "google_artifact_registry_repository" "repo" {
  project       = var.project_id
  location      = var.region
  repository_id = "ace-lab-05-repo-${random_id.suffix.hex}"
  description   = "ACE Lab 05 GKE application images built remotely via Cloud Build"
  format        = "DOCKER"
  labels        = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket" "private_data" {
  project                     = var.project_id
  name                        = "ace-lab-05-data-${random_id.suffix.hex}"
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true
  labels                      = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket_object" "welcome_config" {
  bucket = google_storage_bucket.private_data.name
  name   = "config/cluster-welcome.json"
  content = jsonencode({
    lab      = "lab-05-gke-kubectl-workload-identity"
    message  = "Workload Identity Federation handshake verified without static JSON keys!"
    verified = true
  })
}

# Least-privilege GKE Node Service Account (pulls images from Artifact Registry; NO GCS bucket access!)
resource "google_service_account" "node_sa" {
  project      = var.project_id
  account_id   = "ace-lab-05-node-${random_id.suffix.hex}"
  display_name = "ACE Lab 05 GKE Node Pool SA"

  depends_on = [google_project_service.apis]
}

resource "google_project_iam_member" "node_default_role" {
  project = var.project_id
  role    = "roles/container.defaultNodeServiceAccount"
  member  = "serviceAccount:${google_service_account.node_sa.email}"
}

resource "google_artifact_registry_repository_iam_member" "node_ar_reader" {
  project    = var.project_id
  location   = google_artifact_registry_repository.repo.location
  repository = google_artifact_registry_repository.repo.name
  role       = "roles/artifactregistry.reader"
  member     = "serviceAccount:${google_service_account.node_sa.email}"
}

# Dedicated Application Google Service Account (app-gsa) holding GCS Object Viewer on the bucket.
# INTENTIONAL DEFECT FOR LAB 05 BREAK/FIX:
# We deliberately omit `roles/iam.workloadIdentityUser` binding between `app-gsa` and
# `serviceAccount:${var.project_id}.svc.id.goog[lab-app/app-ksa]` (and `k8s/deployment.yaml`
# omits the `iam.gke.io/gcp-service-account` KSA annotation), causing the Pod to log HTTP 403!
resource "google_service_account" "app_gsa" {
  project      = var.project_id
  account_id   = "ace-lab-05-app-${random_id.suffix.hex}"
  display_name = "ACE Lab 05 Workload Identity Application GSA"

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket_iam_member" "app_gsa_viewer" {
  bucket = google_storage_bucket.private_data.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.app_gsa.email}"
}

resource "google_container_cluster" "primary" {
  project                  = var.project_id
  name                     = "ace-lab-05-gke-${random_id.suffix.hex}"
  location                 = var.zone
  network                  = google_compute_network.gke_vpc.id
  subnetwork               = google_compute_subnetwork.gke_subnet.id
  remove_default_node_pool = true
  initial_node_count       = 1
  deletion_protection      = false
  resource_labels          = local.common_labels

  ip_allocation_policy {
    cluster_secondary_range_name  = "pods-range"
    services_secondary_range_name = "services-range"
  }

  workload_identity_config {
    workload_pool = "${var.project_id}.svc.id.goog"
  }

  depends_on = [
    google_project_service.apis,
    google_project_iam_member.node_default_role,
  ]
}

resource "google_container_node_pool" "app_pool" {
  project            = var.project_id
  name               = "ace-lab-05-pool"
  location           = var.zone
  cluster            = google_container_cluster.primary.name
  initial_node_count = 1

  autoscaling {
    min_node_count = 1
    max_node_count = 2
  }

  node_config {
    machine_type    = "e2-medium"
    disk_size_gb    = 20
    disk_type       = "pd-standard"
    service_account = google_service_account.node_sa.email
    oauth_scopes    = ["https://www.googleapis.com/auth/cloud-platform"]
    labels          = local.common_labels

    workload_metadata_config {
      mode = "GKE_METADATA"
    }
  }
}
