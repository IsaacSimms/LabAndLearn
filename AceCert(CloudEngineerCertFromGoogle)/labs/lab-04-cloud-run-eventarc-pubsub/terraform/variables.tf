variable "project_id" {
  description = "GCP sandbox Project ID"
  type        = string
}

variable "region" {
  description = "Primary GCP region for Artifact Registry, Cloud Run, GCS & Eventarc"
  type        = string
  default     = "us-central1"
}

variable "zone" {
  description = "Primary GCP zone"
  type        = string
  default     = "us-central1-a"
}

variable "secondary_region" {
  description = "Secondary GCP region"
  type        = string
  default     = "us-east1"
}
