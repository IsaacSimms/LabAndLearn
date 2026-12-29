locals {
  lab_id = "lab-02"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "compute.googleapis.com",
    "iap.googleapis.com",
    "logging.googleapis.com",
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

resource "google_compute_network" "vpc" {
  project                 = var.project_id
  name                    = "ace-lab-02-vpc-${random_id.suffix.hex}"
  auto_create_subnetworks = false
  routing_mode            = "GLOBAL"

  depends_on = [google_project_service.apis]
}

resource "google_compute_subnetwork" "frontend" {
  project                  = var.project_id
  name                     = "ace-lab-02-frontend-${random_id.suffix.hex}"
  region                   = var.region
  network                  = google_compute_network.vpc.id
  ip_cidr_range            = "10.20.0.0/24"
  private_ip_google_access = true

  log_config {
    aggregation_interval = "INTERVAL_5_SEC"
    flow_sampling        = 0.5
    metadata             = "INCLUDE_ALL_METADATA"
  }
}

resource "google_compute_subnetwork" "backend" {
  project                  = var.project_id
  name                     = "ace-lab-02-backend-${random_id.suffix.hex}"
  region                   = var.secondary_region
  network                  = google_compute_network.vpc.id
  ip_cidr_range            = "10.20.4.0/24"
  private_ip_google_access = true
}

resource "google_compute_router" "nat_router" {
  project = var.project_id
  name    = "ace-lab-02-router-${random_id.suffix.hex}"
  region  = var.region
  network = google_compute_network.vpc.id
}

resource "google_compute_router_nat" "public_nat" {
  project                            = var.project_id
  name                               = "ace-lab-02-nat-${random_id.suffix.hex}"
  router                             = google_compute_router.nat_router.name
  region                             = google_compute_router.nat_router.region
  nat_ip_allocate_option             = "AUTO_ONLY"
  source_subnetwork_ip_ranges_to_nat = "ALL_SUBNETWORKS_ALL_IP_RANGES"

  log_config {
    enable = true
    filter = "ERRORS_ONLY"
  }
}

resource "google_service_account" "client_sa" {
  project      = var.project_id
  account_id   = "ace-lab-02-client-${random_id.suffix.hex}"
  display_name = "ACE Lab 02 Frontend Client VM Identity"

  depends_on = [google_project_service.apis]
}

resource "google_service_account" "api_sa" {
  project      = var.project_id
  account_id   = "ace-lab-02-api-${random_id.suffix.hex}"
  display_name = "ACE Lab 02 Backend API VM Identity"

  depends_on = [google_project_service.apis]
}

# Private GCS bucket holding the cross-compiled Go server binary; api-vm downloads it
# over Private Google Access (proving zero-public-IP, zero-Cloud-NAT Google API reachability).
resource "google_storage_bucket" "binaries" {
  project                     = var.project_id
  name                        = "ace-lab-02-bins-${random_id.suffix.hex}"
  location                    = var.secondary_region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true
  labels                      = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket_iam_member" "api_binary_reader" {
  bucket = google_storage_bucket.binaries.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.api_sa.email}"
}

resource "google_storage_bucket_object" "server_binary" {
  bucket = google_storage_bucket.binaries.name
  name   = "server-linux-amd64"
  source = "${path.module}/../bin/server-linux-amd64"
}

# INTENTIONAL DEFECT 1: IAP SSH firewall rule specifies a bogus private CIDR
# instead of Google's IAP TCP forwarding prober range (35.235.240.0/20).
resource "google_compute_firewall" "iap_ssh" {
  project   = var.project_id
  name      = "ace-lab-02-allow-iap-ssh-${random_id.suffix.hex}"
  network   = google_compute_network.vpc.name
  direction = "INGRESS"
  priority  = 1000

  allow {
    protocol = "tcp"
    ports    = ["22"]
  }

  source_ranges = ["10.255.255.0/24"]
}

# INTENTIONAL DEFECT 2: Service-account-targeted inter-VM rule is disabled,
# points at TCP 9090 instead of 8080, and sets api_sa as both source and target.
resource "google_compute_firewall" "internal_api" {
  project   = var.project_id
  name      = "ace-lab-02-allow-api-${random_id.suffix.hex}"
  network   = google_compute_network.vpc.name
  direction = "INGRESS"
  priority  = 1000
  disabled  = true

  allow {
    protocol = "tcp"
    ports    = ["9090"]
  }

  source_service_accounts = [google_service_account.api_sa.email]
  target_service_accounts = [google_service_account.api_sa.email]

  log_config {
    metadata = "INCLUDE_ALL_METADATA"
  }
}

# INTENTIONAL DEFECT 3: client-vm sets enable-oslogin=FALSE instead of TRUE.
resource "google_compute_instance" "client_vm" {
  project                   = var.project_id
  name                      = "ace-lab-02-client-${random_id.suffix.hex}"
  machine_type              = "e2-micro"
  zone                      = var.zone
  labels                    = local.common_labels
  allow_stopping_for_update = true

  boot_disk {
    initialize_params {
      image = "debian-cloud/debian-12"
      size  = 10
      type  = "pd-balanced"
    }
  }

  network_interface {
    subnetwork = google_compute_subnetwork.frontend.id
  }

  metadata = {
    enable-oslogin = "FALSE"
  }

  service_account {
    email  = google_service_account.client_sa.email
    scopes = ["cloud-platform"]
  }
}

resource "google_compute_instance" "api_vm" {
  project                   = var.project_id
  name                      = "ace-lab-02-api-${random_id.suffix.hex}"
  machine_type              = "e2-micro"
  zone                      = var.secondary_zone
  labels                    = local.common_labels
  allow_stopping_for_update = true

  boot_disk {
    initialize_params {
      image = "debian-cloud/debian-12"
      size  = 10
      type  = "pd-balanced"
    }
  }

  network_interface {
    subnetwork = google_compute_subnetwork.backend.id
  }

  metadata = {
    enable-oslogin = "TRUE"
  }

  metadata_startup_script = <<-EOT
    #!/usr/bin/env bash
    set -euo pipefail
    TOKEN="$(curl -fsSL -H 'Metadata-Flavor: Google' 'http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token' | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')"
    curl -fsSL -H "Authorization: Bearer $${TOKEN}" \
      "https://storage.googleapis.com/storage/v1/b/${google_storage_bucket.binaries.name}/o/server-linux-amd64?alt=media" \
      -o /usr/local/bin/ace-server
    chmod +x /usr/local/bin/ace-server

    cat <<'UNIT' >/etc/systemd/system/ace-status.service
    [Unit]
    Description=ACE Lab 02 Private Go HTTP Status Server
    After=network-online.target

    [Service]
    ExecStart=/usr/local/bin/ace-server --host 0.0.0.0 --port 8080
    Restart=always
    RestartSec=2

    [Install]
    WantedBy=multi-user.target
    UNIT

    systemctl daemon-reload
    systemctl enable --now ace-status.service
  EOT

  service_account {
    email  = google_service_account.api_sa.email
    scopes = ["cloud-platform"]
  }

  depends_on = [
    google_storage_bucket_iam_member.api_binary_reader,
    google_storage_bucket_object.server_binary,
  ]
}
