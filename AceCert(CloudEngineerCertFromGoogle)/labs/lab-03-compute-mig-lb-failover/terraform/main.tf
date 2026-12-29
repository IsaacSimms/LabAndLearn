locals {
  lab_id = "lab-03"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "compute.googleapis.com",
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

resource "google_compute_network" "vpc" {
  project                 = var.project_id
  name                    = "ace-lab-03-vpc-${random_id.suffix.hex}"
  auto_create_subnetworks = false

  depends_on = [google_project_service.apis]
}

resource "google_compute_subnetwork" "app_subnet" {
  project                  = var.project_id
  name                     = "ace-lab-03-subnet-${random_id.suffix.hex}"
  region                   = var.region
  network                  = google_compute_network.vpc.id
  ip_cidr_range            = "10.30.0.0/24"
  private_ip_google_access = true
}

resource "google_service_account" "mig_sa" {
  project      = var.project_id
  account_id   = "ace-lab-03-mig-${random_id.suffix.hex}"
  display_name = "ACE Lab 03 Regional MIG Backend SA"

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket" "binaries" {
  project                     = var.project_id
  name                        = "ace-lab-03-bins-${random_id.suffix.hex}"
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true
  labels                      = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket_iam_member" "mig_binary_reader" {
  bucket = google_storage_bucket.binaries.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.mig_sa.email}"
}

resource "google_storage_bucket_object" "status_binary" {
  bucket = google_storage_bucket.binaries.name
  name   = "status-server-linux-amd64"
  source = "${path.module}/../bin/status-server-linux-amd64"
}

resource "google_compute_firewall" "allow_iap" {
  project   = var.project_id
  name      = "ace-lab-03-allow-iap-${random_id.suffix.hex}"
  network   = google_compute_network.vpc.name
  direction = "INGRESS"
  priority  = 1000

  allow {
    protocol = "tcp"
    ports    = ["22", "8080"]
  }

  source_ranges = ["35.235.240.0/20"]
}

# INTENTIONAL DEFECT: Health-check firewall rule only permits internal subnet traffic
# (10.30.0.0/24) instead of Google's GFE / health-check prober CIDRs
# (130.211.0.0/22 and 35.191.0.0/16), causing HTTP 502!
resource "google_compute_firewall" "allow_health_check" {
  project   = var.project_id
  name      = "ace-lab-03-allow-hc-${random_id.suffix.hex}"
  network   = google_compute_network.vpc.name
  direction = "INGRESS"
  priority  = 1000

  allow {
    protocol = "tcp"
    ports    = ["8080"]
  }

  source_ranges = ["10.30.0.0/24"]
  target_tags   = ["ace-lab-03-mig"]
}

resource "google_compute_health_check" "http_hc" {
  project             = var.project_id
  name                = "ace-lab-03-hc-${random_id.suffix.hex}"
  check_interval_sec  = 5
  timeout_sec         = 3
  healthy_threshold   = 2
  unhealthy_threshold = 2

  http_health_check {
    port         = 8080
    request_path = "/healthz"
  }

  depends_on = [google_project_service.apis]
}

resource "google_compute_region_instance_template" "web_tpl_v1" {
  project      = var.project_id
  name_prefix  = "ace-lab-03-tpl-v1-"
  region       = var.region
  machine_type = "e2-micro"
  tags         = ["ace-lab-03-mig"]
  labels       = local.common_labels

  disk {
    source_image = "debian-cloud/debian-12"
    auto_delete  = true
    boot         = true
    disk_size_gb = 10
    disk_type    = "pd-balanced"
  }

  network_interface {
    subnetwork = google_compute_subnetwork.app_subnet.id
  }

  metadata = {
    enable-oslogin = "TRUE"
  }

  metadata_startup_script = <<-EOT
    #!/usr/bin/env bash
    set -euo pipefail
    TOKEN="$(curl -fsSL -H 'Metadata-Flavor: Google' 'http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token' | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')"
    curl -fsSL -H "Authorization: Bearer $${TOKEN}" \
      "https://storage.googleapis.com/storage/v1/b/${google_storage_bucket.binaries.name}/o/status-server-linux-amd64?alt=media" \
      -o /usr/local/bin/status-server
    chmod +x /usr/local/bin/status-server

    cat <<'UNIT' >/etc/systemd/system/ace-mig-web.service
    [Unit]
    Description=ACE Lab 03 MIG Go Status Server (v1)
    After=network-online.target

    [Service]
    Environment=APP_VERSION=v1
    ExecStart=/usr/local/bin/status-server --host 0.0.0.0 --port 8080
    Restart=always
    RestartSec=2

    [Install]
    WantedBy=multi-user.target
    UNIT

    systemctl daemon-reload
    systemctl enable --now ace-mig-web.service
  EOT

  service_account {
    email  = google_service_account.mig_sa.email
    scopes = ["cloud-platform"]
  }

  lifecycle {
    create_before_destroy = true
  }

  depends_on = [
    google_storage_bucket_iam_member.mig_binary_reader,
    google_storage_bucket_object.status_binary,
  ]
}

resource "google_compute_region_instance_template" "web_tpl_v2" {
  project      = var.project_id
  name_prefix  = "ace-lab-03-tpl-v2-"
  region       = var.region
  machine_type = "e2-micro"
  tags         = ["ace-lab-03-mig"]
  labels       = local.common_labels

  disk {
    source_image = "debian-cloud/debian-12"
    auto_delete  = true
    boot         = true
    disk_size_gb = 10
    disk_type    = "pd-balanced"
  }

  network_interface {
    subnetwork = google_compute_subnetwork.app_subnet.id
  }

  metadata = {
    enable-oslogin = "TRUE"
  }

  metadata_startup_script = <<-EOT
    #!/usr/bin/env bash
    set -euo pipefail
    TOKEN="$(curl -fsSL -H 'Metadata-Flavor: Google' 'http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token' | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')"
    curl -fsSL -H "Authorization: Bearer $${TOKEN}" \
      "https://storage.googleapis.com/storage/v1/b/${google_storage_bucket.binaries.name}/o/status-server-linux-amd64?alt=media" \
      -o /usr/local/bin/status-server
    chmod +x /usr/local/bin/status-server

    cat <<'UNIT' >/etc/systemd/system/ace-mig-web.service
    [Unit]
    Description=ACE Lab 03 MIG Go Status Server (v2)
    After=network-online.target

    [Service]
    Environment=APP_VERSION=v2
    ExecStart=/usr/local/bin/status-server --host 0.0.0.0 --port 8080
    Restart=always
    RestartSec=2

    [Install]
    WantedBy=multi-user.target
    UNIT

    systemctl daemon-reload
    systemctl enable --now ace-mig-web.service
  EOT

  service_account {
    email  = google_service_account.mig_sa.email
    scopes = ["cloud-platform"]
  }

  lifecycle {
    create_before_destroy = true
  }

  depends_on = [
    google_storage_bucket_iam_member.mig_binary_reader,
    google_storage_bucket_object.status_binary,
  ]
}

resource "google_compute_region_instance_group_manager" "web_mig" {
  project                   = var.project_id
  name                      = "ace-lab-03-mig-${random_id.suffix.hex}"
  region                    = var.region
  base_instance_name        = "ace-lab-03-web"
  distribution_policy_zones = [var.zone, var.secondary_zone_in_region]

  version {
    name              = "v1"
    instance_template = google_compute_region_instance_template.web_tpl_v1.self_link
  }

  named_port {
    name = "http"
    port = 8080
  }

  auto_healing_policies {
    health_check      = google_compute_health_check.http_hc.id
    initial_delay_sec = 120
  }

  depends_on = [google_compute_region_instance_template.web_tpl_v2]
}

resource "google_compute_region_autoscaler" "web_autoscaler" {
  project = var.project_id
  name    = "ace-lab-03-autoscaler-${random_id.suffix.hex}"
  region  = var.region
  target  = google_compute_region_instance_group_manager.web_mig.id

  autoscaling_policy {
    min_replicas    = 2
    max_replicas    = 4
    cooldown_period = 60

    cpu_utilization {
      target = 0.6
    }
  }
}

resource "google_compute_global_address" "lb_ip" {
  project = var.project_id
  name    = "ace-lab-03-lb-ip-${random_id.suffix.hex}"

  depends_on = [google_project_service.apis]
}

resource "google_compute_backend_service" "web_backend" {
  project               = var.project_id
  name                  = "ace-lab-03-backend-${random_id.suffix.hex}"
  protocol              = "HTTP"
  port_name             = "http"
  load_balancing_scheme = "EXTERNAL_MANAGED"
  timeout_sec           = 10
  health_checks         = [google_compute_health_check.http_hc.id]

  backend {
    group           = google_compute_region_instance_group_manager.web_mig.instance_group
    balancing_mode  = "UTILIZATION"
    capacity_scaler = 1.0
  }
}

resource "google_compute_url_map" "web_url_map" {
  project         = var.project_id
  name            = "ace-lab-03-url-map-${random_id.suffix.hex}"
  default_service = google_compute_backend_service.web_backend.id
}

resource "google_compute_target_http_proxy" "web_http_proxy" {
  project = var.project_id
  name    = "ace-lab-03-http-proxy-${random_id.suffix.hex}"
  url_map = google_compute_url_map.web_url_map.id
}

resource "google_compute_global_forwarding_rule" "web_fwd_rule" {
  project               = var.project_id
  name                  = "ace-lab-03-fwd-${random_id.suffix.hex}"
  load_balancing_scheme = "EXTERNAL_MANAGED"
  port_range            = "80"
  ip_address            = google_compute_global_address.lb_ip.id
  target                = google_compute_target_http_proxy.web_http_proxy.id
}

resource "google_compute_disk" "data_disk" {
  project = var.project_id
  name    = "ace-lab-03-data-${random_id.suffix.hex}"
  type    = "pd-balanced"
  zone    = var.zone
  size    = 10
  labels  = local.common_labels

  lifecycle {
    ignore_changes = [size]
  }

  depends_on = [google_project_service.apis]
}

resource "google_compute_instance" "storage_vm" {
  project                   = var.project_id
  name                      = "ace-lab-03-storage-vm-${random_id.suffix.hex}"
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

  attached_disk {
    source      = google_compute_disk.data_disk.id
    device_name = "lab-data-disk"
  }

  network_interface {
    subnetwork = google_compute_subnetwork.app_subnet.id
  }

  metadata = {
    enable-oslogin = "TRUE"
  }

  lifecycle {
    ignore_changes = [attached_disk]
  }
}
