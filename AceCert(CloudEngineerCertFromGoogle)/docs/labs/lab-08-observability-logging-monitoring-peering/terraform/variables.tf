variable "project_id" {
  description = "GCP sandbox Project ID"
  type        = string
}

variable "region" {
  description = "Primary GCP region for VPC subnets, Cloud Run & Artifact Registry"
  type        = string
  default     = "us-central1"
}

variable "zone" {
  description = "Primary GCP zone for Ops Agent VM and peered target VM"
  type        = string
  default     = "us-central1-a"
}

variable "secondary_region" {
  description = "Secondary GCP region"
  type        = string
  default     = "us-east1"
}
