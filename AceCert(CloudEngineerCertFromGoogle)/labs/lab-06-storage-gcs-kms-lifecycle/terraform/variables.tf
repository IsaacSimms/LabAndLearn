variable "project_id" {
  description = "GCP sandbox Project ID"
  type        = string
}

variable "region" {
  description = "First placement region for the Configurable Dual-Region GCS bucket"
  type        = string
  default     = "us-central1"
}

variable "zone" {
  description = "Primary GCP zone"
  type        = string
  default     = "us-central1-a"
}

variable "secondary_region" {
  description = "Second placement region for the Configurable Dual-Region GCS bucket"
  type        = string
  default     = "us-east1"
}
