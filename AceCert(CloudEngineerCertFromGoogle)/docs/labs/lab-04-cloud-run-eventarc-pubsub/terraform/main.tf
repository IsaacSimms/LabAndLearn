locals {
  lab_id = "lab-04"
  common_labels = {
    managed-by = "ace-labs"
    lab        = local.lab_id
  }
  required_apis = toset([
    "artifactregistry.googleapis.com",
    "cloudbuild.googleapis.com",
    "eventarc.googleapis.com",
    "logging.googleapis.com",
    "pubsub.googleapis.com",
    "run.googleapis.com",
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

data "google_project" "current" {
  project_id = var.project_id
  depends_on = [google_project_service.apis]
}

data "google_storage_project_service_account" "gcs_account" {
  project    = var.project_id
  depends_on = [google_project_service.apis]
}

# Required for direct Cloud Storage -> Eventarc triggers (GCS service agent publishes underlying events)
resource "google_project_iam_member" "gcs_pubsub_publisher" {
  project = var.project_id
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:${data.google_storage_project_service_account.gcs_account.email_address}"
}

resource "google_artifact_registry_repository" "repo" {
  project       = var.project_id
  location      = var.region
  repository_id = "ace-lab-04-repo-${random_id.suffix.hex}"
  description   = "ACE Lab 04 Cloud Run container images (built via Cloud Build)"
  format        = "DOCKER"
  labels        = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_storage_bucket" "uploads" {
  project                     = var.project_id
  name                        = "ace-lab-04-uploads-${random_id.suffix.hex}"
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true
  labels                      = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_pubsub_topic" "events" {
  project = var.project_id
  name    = "ace-lab-04-events-${random_id.suffix.hex}"
  labels  = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_pubsub_topic" "dead_letter" {
  project = var.project_id
  name    = "ace-lab-04-dlq-${random_id.suffix.hex}"
  labels  = local.common_labels

  depends_on = [google_project_service.apis]
}

resource "google_pubsub_subscription" "dlq_pull" {
  project = var.project_id
  name    = "ace-lab-04-dlq-sub-${random_id.suffix.hex}"
  topic   = google_pubsub_topic.dead_letter.id
  labels  = local.common_labels
}

resource "google_service_account" "ingest_sa" {
  project      = var.project_id
  account_id   = "ace-lab-04-ingest-${random_id.suffix.hex}"
  display_name = "ACE Lab 04 Cloud Run Ingest API SA"

  depends_on = [google_project_service.apis]
}

resource "google_service_account" "worker_sa" {
  project      = var.project_id
  account_id   = "ace-lab-04-worker-${random_id.suffix.hex}"
  display_name = "ACE Lab 04 Cloud Run Event Worker SA"

  depends_on = [google_project_service.apis]
}

resource "google_service_account" "trigger_sa" {
  project      = var.project_id
  account_id   = "ace-lab-04-trig-${random_id.suffix.hex}"
  display_name = "ACE Lab 04 Pub/Sub Push & Eventarc Invoker SA"

  depends_on = [google_project_service.apis]
}

resource "google_pubsub_topic_iam_member" "ingest_publisher" {
  project = var.project_id
  topic   = google_pubsub_topic.events.name
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:${google_service_account.ingest_sa.email}"
}

resource "google_storage_bucket_iam_member" "worker_object_viewer" {
  bucket = google_storage_bucket.uploads.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.worker_sa.email}"
}

resource "google_project_iam_member" "trigger_eventarc_receiver" {
  project = var.project_id
  role    = "roles/eventarc.eventReceiver"
  member  = "serviceAccount:${google_service_account.trigger_sa.email}"
}

# Allow Google's Pub/Sub service agent to mint OIDC push tokens as trigger_sa & forward to DLQ
resource "google_service_account_iam_member" "pubsub_token_creator_on_trigger_sa" {
  service_account_id = google_service_account.trigger_sa.name
  role               = "roles/iam.serviceAccountTokenCreator"
  member             = "serviceAccount:service-${data.google_project.current.number}@gcp-sa-pubsub.iam.gserviceaccount.com"
}

resource "google_pubsub_topic_iam_member" "pubsub_dlq_publisher" {
  project = var.project_id
  topic   = google_pubsub_topic.dead_letter.name
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:service-${data.google_project.current.number}@gcp-sa-pubsub.iam.gserviceaccount.com"
}

resource "google_cloud_run_v2_service" "ingest_api" {
  project             = var.project_id
  name                = "ace-lab-04-ingest-${random_id.suffix.hex}"
  location            = var.region
  ingress             = "INGRESS_TRAFFIC_ALL"
  deletion_protection = false
  labels              = local.common_labels

  template {
    service_account                  = google_service_account.ingest_sa.email
    max_instance_request_concurrency = 80

    scaling {
      min_instance_count = 0
      max_instance_count = 3
    }

    containers {
      image = "us-docker.pkg.dev/cloudrun/container/hello"

      env {
        name  = "PROJECT_ID"
        value = var.project_id
      }
      env {
        name  = "PUBSUB_TOPIC"
        value = google_pubsub_topic.events.name
      }
      env {
        name  = "RELEASE_CHANNEL"
        value = "stable-v1"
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

resource "google_cloud_run_v2_service" "event_worker" {
  project             = var.project_id
  name                = "ace-lab-04-worker-${random_id.suffix.hex}"
  location            = var.region
  ingress             = "INGRESS_TRAFFIC_ALL"
  deletion_protection = false
  labels              = local.common_labels

  template {
    service_account                  = google_service_account.worker_sa.email
    max_instance_request_concurrency = 40

    scaling {
      min_instance_count = 0
      max_instance_count = 3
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

# INTENTIONAL DEFECT FOR LAB 04 BREAK/FIX:
# Cloud Run services require authenticated invocations by default. Both the Pub/Sub
# push subscription and the Eventarc GCS trigger authenticate using `trigger_sa`,
# EXCEPT `trigger_sa` is deliberately missing `roles/run.invoker` on `event_worker`!
# Unfixed deliveries receive HTTP 403 Forbidden and accumulate in `dead_letter`.

resource "google_pubsub_subscription" "events_push" {
  project              = var.project_id
  name                 = "ace-lab-04-events-push-${random_id.suffix.hex}"
  topic                = google_pubsub_topic.events.id
  ack_deadline_seconds = 20
  labels               = local.common_labels

  push_config {
    push_endpoint = "${google_cloud_run_v2_service.event_worker.uri}/pubsub"

    oidc_token {
      service_account_email = google_service_account.trigger_sa.email
    }
  }

  dead_letter_policy {
    dead_letter_topic     = google_pubsub_topic.dead_letter.id
    max_delivery_attempts = 5
  }

  depends_on = [google_service_account_iam_member.pubsub_token_creator_on_trigger_sa]
}

resource "google_pubsub_subscription_iam_member" "pubsub_dlq_subscriber" {
  project      = var.project_id
  subscription = google_pubsub_subscription.events_push.name
  role         = "roles/pubsub.subscriber"
  member       = "serviceAccount:service-${data.google_project.current.number}@gcp-sa-pubsub.iam.gserviceaccount.com"
}

resource "google_eventarc_trigger" "gcs_finalize" {
  project  = var.project_id
  name     = "ace-lab-04-gcs-trig-${random_id.suffix.hex}"
  location = var.region
  labels   = local.common_labels

  matching_criteria {
    attribute = "type"
    value     = "google.cloud.storage.object.v1.finalized"
  }

  matching_criteria {
    attribute = "bucket"
    value     = google_storage_bucket.uploads.name
  }

  destination {
    cloud_run_service {
      service = google_cloud_run_v2_service.event_worker.name
      region  = var.region
      path    = "/cloudevent"
    }
  }

  service_account = google_service_account.trigger_sa.email

  depends_on = [
    google_project_iam_member.gcs_pubsub_publisher,
    google_project_iam_member.trigger_eventarc_receiver,
  ]
}
