variable "project_id" {
  description = "GCP sandbox Project ID"
  type        = string
}

variable "region" {
  description = "Primary GCP region for Artifact Registry, VPC subnet & GCS bucket"
  type        = string
  default     = "us-central1"
}

variable "zone" {
  description = "Single GCP zone for the minimal GKE Standard cluster (eligible for 1 free zonal control plane)"
  type        = string
  default     = "us-central1-a"
}

variable "secondary_region" {
  description = "Secondary GCP region"
  type        = string
  default     = "us-east1"
}
