variable "project_id" {
  description = "GCP sandbox Project ID"
  type        = string
}

variable "region" {
  description = "Primary GCP region for the Regional MIG and subnet"
  type        = string
  default     = "us-central1"
}

variable "zone" {
  description = "Primary zone for the auxiliary disk-ops VM and first MIG zone"
  type        = string
  default     = "us-central1-a"
}

variable "secondary_zone_in_region" {
  description = "Second zone inside var.region for multi-zone Regional MIG distribution"
  type        = string
  default     = "us-central1-b"
}

variable "secondary_region" {
  description = "Secondary GCP region (kept for uniform suite CLI/env compatibility)"
  type        = string
  default     = "us-east1"
}
