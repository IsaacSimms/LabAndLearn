locals {
  lab_id = "lab-08"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "artifactregistry.googleapis.com",
    "bigquery.googleapis.com",
    "cloudbuild.googleapis.com",
    "cloudtrace.googleapis.com",
    "compute.googleapis.com",
    "iap.googleapis.com",
    "logging.googleapis.com",
    "monitoring.googleapis.com",
    "run.googleapis.com",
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

# ---------------------------------------------------------------------------
# 1. Two Custom-Mode VPCs with Deliberately One-Sided (INACTIVE) VPC Peering
# ---------------------------------------------------------------------------
resource "google_compute_network" "vpc_alpha" {
  project                 = var.project_id
  name                    = "ace-lab-08-alpha-${random_id.suffix.hex}"
  auto_create_subnetworks = false

  depends_on = [google_project_service.apis]
}

resource "google_compute_subnetwork" "subnet_alpha" {
  project                  = var.project_id
  name                     = "ace-lab-08-alpha-sub-${random_id.suffix.hex}"
  region                   = var.region
  network                  = google_compute_network.vpc_alpha.id
  ip_cidr_range            = "10.80.1.0/24"
  private_ip_google_access = true
}

resource "google_compute_router" "alpha_router" {
  project = var.project_id
  name    = "ace-lab-08-alpha-rtr-${random_id.suffix.hex}"
  region  = var.region
  network = google_compute_network.vpc_alpha.id
}

resource "google_compute_router_nat" "alpha_nat" {
  project                            = var.project_id
  name                               = "ace-lab-08-alpha-nat-${random_id.suffix.hex}"
  router                             = google_compute_router.alpha_router.name
  region                             = google_compute_router.alpha_router.region
  nat_ip_allocate_option             = "AUTO_ONLY"
  source_subnetwork_ip_ranges_to_nat = "ALL_SUBNETWORKS_ALL_IP_RANGES"
}

resource "google_compute_network" "vpc_beta" {
  project                 = var.project_id
  name                    = "ace-lab-08-beta-${random_id.suffix.hex}"
  auto_create_subnetworks = false

  depends_on = [google_project_service.apis]
}

# Automatically remove any learner-created reciprocal peering on vpc_beta during
# `terraform destroy` so `vpc_beta` deletion succeeds in one single pass.
resource "terraform_data" "cleanup_beta_peering" {
  input = {
    project  = var.project_id
    vpc_beta = google_compute_network.vpc_beta.name
  }

  provisioner "local-exec" {
    when    = destroy
    command = "for p in $(gcloud compute networks peerings list --network=${self.input.vpc_beta} --project=${self.input.project} --format='value(peerings.name)' 2>/dev/null | tr ';' ' '); do gcloud compute networks peerings delete \"$p\" --network=${self.input.vpc_beta} --project=${self.input.project} --quiet 2>/dev/null || true; done"
  }
}

resource "google_compute_subnetwork" "subnet_beta" {
  project                  = var.project_id
  name                     = "ace-lab-08-beta-sub-${random_id.suffix.hex}"
  region                   = var.region
  network                  = google_compute_network.vpc_beta.id
  ip_cidr_range            = "10.80.2.0/24"
  private_ip_google_access = true
}

# INTENTIONAL DEFECT FOR LAB 08 BREAK/FIX:
# VPC Network Peering requires symmetrical peering configurations on BOTH VPCs to
# transition to ACTIVE and exchange subnet routes. We configure vpc_alpha -> vpc_beta
# here and deliberately omit the reciprocal vpc_beta -> vpc_alpha peering leg!
resource "google_compute_network_peering" "alpha_to_beta" {
  name                 = "ace-lab-08-alpha-to-beta"
  network              = google_compute_network.vpc_alpha.self_link
  peer_network         = google_compute_network.vpc_beta.self_link
  export_custom_routes = true
  import_custom_routes = true
}

resource "google_compute_firewall" "alpha_iap_ssh" {
  project   = var.project_id
  name      = "ace-lab-08-alpha-iap-${random_id.suffix.hex}"
  network   = google_compute_network.vpc_alpha.name
  direction = "INGRESS"

  allow {
    protocol = "tcp"
    ports    = ["22"]
  }

  source_ranges = ["35.235.240.0/20"]
}

resource "google_compute_firewall" "beta_allow_from_alpha_and_iap" {
  project   = var.project_id
  name      = "ace-lab-08-beta-allow-${random_id.suffix.hex}"
  network   = google_compute_network.vpc_beta.name
  direction = "INGRESS"

  allow {
    protocol = "tcp"
    ports    = ["22", "8080"]
  }
  allow {
    protocol = "icmp"
  }

  source_ranges = [
    "35.235.240.0/20",
    "10.80.1.0/24",
  ]
}

# ---------------------------------------------------------------------------
# 2. Compute Engine VM with Ops Agent (vpc-alpha) + Peered Responder (vpc-beta)
# ---------------------------------------------------------------------------
resource "google_service_account" "ops_sa" {
  project      = var.project_id
  account_id   = "ace-lab-08-ops-${random_id.suffix.hex}"
  display_name = "ACE Lab 08 Ops Agent VM Service Account"

  depends_on = [google_project_service.apis]
}

resource "google_project_iam_member" "ops_log_writer" {
  project = var.project_id
  role    = "roles/logging.logWriter"
  member  = "serviceAccount:${google_service_account.ops_sa.email}"
}

resource "google_project_iam_member" "ops_metric_writer" {
  project = var.project_id
  role    = "roles/monitoring.metricWriter"
  member  = "serviceAccount:${google_service_account.ops_sa.email}"
}

resource "google_compute_instance" "ops_vm" {
  project                   = var.project_id
  name                      = "ace-lab-08-ops-vm-${random_id.suffix.hex}"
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
    subnetwork = google_compute_subnetwork.subnet_alpha.id
  }

  metadata = {
    enable-oslogin = "TRUE"
  }

  metadata_startup_script = <<-EOT
    #!/usr/bin/env bash
    set -euo pipefail
    if ! systemctl is-active --quiet google-cloud-ops-agent; then
      curl -sSO https://dl.google.com/cloudagents/add-google-cloud-ops-agent-repo.sh
      bash add-google-cloud-ops-agent-repo.sh --also-install
      rm -f add-google-cloud-ops-agent-repo.sh
    fi
    logger -t ace-lab-08-ops-vm "Ops Agent VM booted and telemetry active"
  EOT

  service_account {
    email  = google_service_account.ops_sa.email
    scopes = ["cloud-platform"]
  }

  depends_on = [
    google_compute_router_nat.alpha_nat,
    google_project_iam_member.ops_log_writer,
    google_project_iam_member.ops_metric_writer,
  ]
}

resource "google_compute_instance" "peer_vm" {
  project                   = var.project_id
  name                      = "ace-lab-08-peer-vm-${random_id.suffix.hex}"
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
    subnetwork = google_compute_subnetwork.subnet_beta.id
  }

  metadata = {
    enable-oslogin = "TRUE"
  }

  metadata_startup_script = <<-EOT
    #!/usr/bin/env bash
    set -euo pipefail
    cat <<'PYEOF' >/opt/peer_ping.py
    from http.server import BaseHTTPRequestHandler, HTTPServer
    import json, socket

    class H(BaseHTTPRequestHandler):
        def do_GET(self):
            body = json.dumps({"vpc": "vpc-beta", "host": socket.gethostname(), "peering": "reachable"}).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
        def log_message(self, *a):
            return

    HTTPServer(("0.0.0.0", 8080), H).serve_forever()
    PYEOF

    cat <<'UNIT' >/etc/systemd/system/peer-ping.service
    [Unit]
    Description=ACE Lab 08 VPC-Beta Peering Target
    After=network-online.target

    [Service]
    ExecStart=/usr/bin/python3 /opt/peer_ping.py
    Restart=always

    [Install]
    WantedBy=multi-user.target
    UNIT

    systemctl daemon-reload
    systemctl enable --now peer-ping.service
  EOT
}

# ---------------------------------------------------------------------------
# 3. Artifact Registry + Cloud Run Traced API (Structured Logs + Cloud Trace)
# ---------------------------------------------------------------------------
resource "google_artifact_registry_repository" "repo" {
  project       = var.project_id
  location      = var.region
  repository_id = "ace-lab-08-repo-${random_id.suffix.hex}"
  description   = "ACE Lab 08 Cloud Run traced-api container repository"
  format        = "DOCKER"
  labels        = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_service_account" "traced_sa" {
  project      = var.project_id
  account_id   = "ace-lab-08-trace-${random_id.suffix.hex}"
  display_name = "ACE Lab 08 Cloud Run Traced API SA"

  depends_on = [google_project_service.apis]
}

resource "google_project_iam_member" "traced_cloudtrace_agent" {
  project = var.project_id
  role    = "roles/cloudtrace.agent"
  member  = "serviceAccount:${google_service_account.traced_sa.email}"
}

resource "google_cloud_run_v2_service" "traced_api" {
  project             = var.project_id
  name                = "ace-lab-08-traced-${random_id.suffix.hex}"
  location            = var.region
  ingress             = "INGRESS_TRAFFIC_ALL"
  deletion_protection = false
  labels              = local.common_labels

  template {
    service_account = google_service_account.traced_sa.email

    scaling {
      min_instance_count = 0
      max_instance_count = 2
    }

    containers {
      image = "us-docker.pkg.dev/cloudrun/container/hello"

      env {
        name  = "PROJECT_ID"
        value = var.project_id
      }
    }
  }

  lifecycle {
    ignore_changes = [
      template[0].containers[0].image,
      template[0].containers[0].env,
      template[0].revision,
      traffic,
      client,
      client_version,
    ]
  }

  depends_on = [google_project_service.apis]
}

# ---------------------------------------------------------------------------
# 4. Log Router Sink -> BigQuery, Log-Based Counter Metric & Alerting Policy
# ---------------------------------------------------------------------------
resource "google_bigquery_dataset" "error_logs" {
  project                    = var.project_id
  dataset_id                 = "ace_lab_08_errors_${random_id.suffix.hex}"
  location                   = "US"
  delete_contents_on_destroy = true
  labels                     = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_logging_project_sink" "error_sink" {
  project                = var.project_id
  name                   = "ace-lab-08-error-sink-${random_id.suffix.hex}"
  destination            = "bigquery.googleapis.com/projects/${var.project_id}/datasets/${google_bigquery_dataset.error_logs.dataset_id}"
  filter                 = "resource.type=\"cloud_run_revision\" AND severity>=ERROR AND jsonPayload.component=\"ace-lab-08-traced-api\""
  unique_writer_identity = true

  bigquery_options {
    use_partitioned_tables = true
  }
}

# Essential Log Sink IAM rule: grant the sink's unique writerIdentity BigQuery Data Editor!
resource "google_bigquery_dataset_iam_member" "sink_bq_writer" {
  project    = var.project_id
  dataset_id = google_bigquery_dataset.error_logs.dataset_id
  role       = "roles/bigquery.dataEditor"
  member     = google_logging_project_sink.error_sink.writer_identity
}

resource "google_logging_metric" "checkout_errors" {
  project     = var.project_id
  name        = "ace_lab_08_checkout_errors_${random_id.suffix.hex}"
  description = "Counts injected checkout ERROR logs emitted by ace-lab-08-traced-api"
  filter      = "resource.type=\"cloud_run_revision\" AND severity>=ERROR AND jsonPayload.event=\"injected_checkout_failure\""

  metric_descriptor {
    metric_kind = "DELTA"
    value_type  = "INT64"
  }

  depends_on = [google_project_service.apis]
}

resource "google_monitoring_alert_policy" "checkout_error_alert" {
  project      = var.project_id
  display_name = "ACE Lab 08 Checkout Error Spike (${random_id.suffix.hex})"
  combiner     = "OR"
  user_labels  = local.common_labels

  conditions {
    display_name = "Injected checkout errors > 2 per 60s"

    condition_threshold {
      filter          = "resource.type = \"cloud_run_revision\" AND metric.type = \"logging.googleapis.com/user/${google_logging_metric.checkout_errors.name}\""
      duration        = "0s"
      comparison      = "COMPARISON_GT"
      threshold_value = 2

      aggregations {
        alignment_period   = "60s"
        per_series_aligner = "ALIGN_SUM"
      }
    }
  }

  depends_on = [google_logging_metric.checkout_errors]
}
