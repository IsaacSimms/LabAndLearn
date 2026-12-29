variable "project_id" {
  description = "GCP sandbox Project ID (standalone personal account compatible)"
  type        = string
}

variable "region" {
  description = "Primary GCP region for regional resources"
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
