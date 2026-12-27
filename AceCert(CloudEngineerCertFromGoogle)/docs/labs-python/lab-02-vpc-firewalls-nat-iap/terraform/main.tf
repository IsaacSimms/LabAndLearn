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
  ])
  server_py = file("${path.module}/../app/server.py")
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
    cat <<'PYEOF' >/opt/ace_server.py
    ${local.server_py}
    PYEOF
    chmod +x /opt/ace_server.py

    cat <<'UNIT' >/etc/systemd/system/ace-status.service
    [Unit]
    Description=ACE Lab 02 Private HTTP Status Server
    After=network-online.target

    [Service]
    ExecStart=/usr/bin/python3 /opt/ace_server.py --host 0.0.0.0 --port 8080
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
}
